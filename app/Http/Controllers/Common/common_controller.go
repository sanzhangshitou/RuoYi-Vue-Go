// Package common 通用控制器（对应 Java 版 com.ruoyi.web.controller.common）。
// 本文件对应 CommonController（通用上传下载）。
package common

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Infrastructure/fileutil"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/response"
	"ruoyi/config"
)

// fileDelimiter 多文件返回值分隔符（对应 CommonController.FILE_DELIMITER）
const fileDelimiter = ","

// CommonUpload 通用上传请求（单个）（对应 uploadFile：POST /common/upload）
func CommonUpload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.ErrorMsg("上传文件不能为空").WriteJson(c)
		return
	}
	// 对应 RuoYiConfig.getUploadPath：profile + "/upload"
	filePath := filepath.Join(config.AppConfig().Ruoyi.Profile, "upload")
	fileName, err := fileutil.Upload(filePath, file)
	if err != nil {
		response.ErrorMsg(err.Error()).WriteJson(c)
		return
	}
	ajax := response.Success()
	ajax.With("url", serverURL(c)+fileName)
	ajax.With("fileName", fileName)
	ajax.With("newFileName", fileutil.Name(fileName))
	ajax.With("originalFilename", file.Filename)
	ajax.WriteJson(c)
}

// CommonUploads 通用上传请求（多个）（对应 uploadFiles：POST /common/uploads）
func CommonUploads(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		response.ErrorMsg("上传文件不能为空").WriteJson(c)
		return
	}
	files := form.File["files"]
	// 对应 RuoYiConfig.getUploadPath：profile + "/upload"
	filePath := filepath.Join(config.AppConfig().Ruoyi.Profile, "upload")

	var urls, fileNames, newFileNames, originalFilenames []string
	for _, file := range files {
		fileName, err := fileutil.Upload(filePath, file)
		if err != nil {
			response.ErrorMsg(err.Error()).WriteJson(c)
			return
		}
		urls = append(urls, serverURL(c)+fileName)
		fileNames = append(fileNames, fileName)
		newFileNames = append(newFileNames, fileutil.Name(fileName))
		originalFilenames = append(originalFilenames, file.Filename)
	}
	ajax := response.Success()
	ajax.With("urls", strings.Join(urls, fileDelimiter))
	ajax.With("fileNames", strings.Join(fileNames, fileDelimiter))
	ajax.With("newFileNames", strings.Join(newFileNames, fileDelimiter))
	ajax.With("originalFilenames", strings.Join(originalFilenames, fileDelimiter))
	ajax.WriteJson(c)
}

// CommonDownload 通用下载请求（对应 fileDownload：GET /common/download?fileName=&delete=）
func CommonDownload(c *gin.Context) {
	fileName := c.Query("fileName")
	if !fileutil.CheckAllowDownload(fileName) {
		panic(exception.NewBizError(fmt.Sprintf("文件名称(%s)非法，不允许下载。", fileName)))
	}
	// 真实文件名：时间戳 + "_" 之后的部分（对应 realFileName 处理）
	realFileName := strconv.FormatInt(time.Now().UnixMilli(), 10) + fileName[strings.Index(fileName, "_")+1:]
	filePath := downloadPath() + fileName

	setAttachmentHeader(c, realFileName)
	if err := writeFile(c, filePath); err != nil {
		panic(exception.NewBizError("下载文件失败: " + err.Error()))
	}
	// 下载后删除（对应 delete 参数）
	if c.Query("delete") == "true" {
		_ = os.Remove(filePath)
	}
}

// CommonDownloadResource 本地资源通用下载（对应 resourceDownload：GET /common/download/resource?resource=）
func CommonDownloadResource(c *gin.Context) {
	resource := c.Query("resource")
	if !fileutil.CheckAllowDownload(resource) {
		panic(exception.NewBizError(fmt.Sprintf("资源文件(%s)非法，不允许下载。", resource)))
	}
	// 本地资源路径：profile + 去掉 /profile 前缀的资源地址
	downloadPath := config.AppConfig().Ruoyi.Profile + fileutil.StripPrefix(resource)
	downloadName := fileutil.Name(downloadPath)

	setAttachmentHeader(c, downloadName)
	if err := writeFile(c, downloadPath); err != nil {
		panic(exception.NewBizError("下载文件失败: " + err.Error()))
	}
}

// downloadPath 下载路径（对应 RuoYiConfig.getDownloadPath：profile + "/download"）
func downloadPath() string {
	return filepath.ToSlash(filepath.Join(config.AppConfig().Ruoyi.Profile, "download")) + "/"
}

// setAttachmentHeader 设置附件下载响应头（对应 FileUtils.setAttachmentResponseHeader）
func setAttachmentHeader(c *gin.Context, realFileName string) {
	percentEncodedFileName := percentEncode(realFileName)
	c.Header("Access-Control-Expose-Headers", "Content-Disposition,download-filename")
	c.Header("Content-disposition", "attachment; filename="+percentEncodedFileName+";filename*=utf-8''"+percentEncodedFileName)
	c.Header("download-filename", percentEncodedFileName)
	c.Header("Content-Type", "application/octet-stream")
}

// percentEncode 文件名百分号编码（对应 FileUtils.percentEncode）
func percentEncode(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// writeFile 输出文件字节（对应 FileUtils.writeBytes）
func writeFile(c *gin.Context, filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	_, err = c.Writer.Write(data)
	return err
}

// serverURL 服务地址前缀（对应 ServerConfig.getUrl：http://ip:port）
func serverURL(c *gin.Context) string {
	return "http://" + c.Request.Host
}
