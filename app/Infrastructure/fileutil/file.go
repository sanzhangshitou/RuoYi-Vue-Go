// Package fileutil 文件上传下载工具（对应 Java 版 FileUploadUtils / FileUtils / MimeTypeUtils）。
package fileutil

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"ruoyi/app/Support/identity"
	"ruoyi/config"
)

const (
	// DefaultMaxSize 默认上传大小限制 50MB（对应 FileUploadUtils.DEFAULT_MAX_SIZE）
	DefaultMaxSize = 50 * 1024 * 1024
	// DefaultFileNameLength 默认文件名长度限制 100（对应 FileUploadUtils.DEFAULT_FILE_NAME_LENGTH）
	DefaultFileNameLength = 100
	// ResourcePrefix 资源映射路径前缀（对应 Constants.RESOURCE_PREFIX）
	ResourcePrefix = "/profile"
)

// DefaultAllowedExtension 默认允许上传的扩展名（对应 MimeTypeUtils.DEFAULT_ALLOWED_EXTENSION）
var DefaultAllowedExtension = []string{
	// 图片
	"bmp", "gif", "jpg", "jpeg", "png",
	// word excel powerpoint
	"doc", "docx", "xls", "xlsx", "ppt", "pptx", "txt",
	// 压缩文件
	"rar", "zip", "gz", "bz2",
	// 视频格式
	"mp4", "avi", "rmvb",
	// pdf
	"pdf",
}

// Extension 获取文件扩展名（对应 FileUploadUtils.getExtension）
func Extension(filename string) string {
	ext := strings.TrimPrefix(filepath.Ext(filename), ".")
	return strings.ToLower(ext)
}

// checkAllowedExtension 校验扩展名白名单（对应 isAllowedExtension）
func checkAllowedExtension(ext string, allowed []string) bool {
	for _, item := range allowed {
		if strings.EqualFold(item, ext) {
			return true
		}
	}
	return false
}

// DatePath 日期目录 yyyy/MM/dd（对应 DateUtils.datePath）
func DatePath() string {
	return time.Now().Format("2006/01/02")
}

// Upload 上传文件（对应 FileUploadUtils.upload）
// 返回 "/profile/yyyy/MM/dd/原文件名_序列.后缀" 形式的相对访问路径
func Upload(baseDir string, file *multipart.FileHeader) (string, error) {
	originalFilename := file.Filename
	// 文件名长度校验
	if len(originalFilename) > DefaultFileNameLength {
		return "", fmt.Errorf("上传的文件名最长%d个字符", DefaultFileNameLength)
	}
	// 文件大小校验
	if file.Size > DefaultMaxSize {
		return "", fmt.Errorf("上传的文件大小超出限制的文件大小！<br/>允许的文件最大大小是：%dMB！", DefaultMaxSize/1024/1024)
	}
	// 扩展名校验
	ext := Extension(originalFilename)
	if !checkAllowedExtension(ext, DefaultAllowedExtension) {
		return "", fmt.Errorf("文件[%s]后缀[%s]不正确，请上传%s格式", originalFilename, ext, strings.Join(DefaultAllowedExtension, ","))
	}

	// 编码文件名（日期目录 + 原文件名 + 序列值 + 后缀，对应 extractFilename）
	baseName := strings.TrimSuffix(filepath.Base(originalFilename), filepath.Ext(originalFilename))
	fileName := fmt.Sprintf("%s/%s_%s.%s", DatePath(), baseName, identity.SeqId(), ext)
	absPath := filepath.Join(baseDir, filepath.FromSlash(fileName))
	if err := os.MkdirAll(filepath.Dir(absPath), os.ModePerm); err != nil {
		return "", err
	}
	if err := saveUploadedFile(file, absPath); err != nil {
		return "", err
	}
	// 对应 getPathFileName：/profile/{相对 profile 的目录}/{文件名}
	return accessPath(baseDir, fileName), nil
}

// accessPath 生成资源访问路径（对应 FileUploadUtils.getPathFileName）
// 例：baseDir=D:/ruoyi/uploadPath/upload → /profile/upload/2026/11/28/xxx.png
func accessPath(baseDir, fileName string) string {
	root := strings.TrimSuffix(filepath.ToSlash(config.AppConfig().Ruoyi.Profile), "/")
	dir := filepath.ToSlash(baseDir)
	rel := strings.Trim(strings.TrimPrefix(dir, root), "/")
	if rel == "" {
		return ResourcePrefix + "/" + fileName
	}
	return ResourcePrefix + "/" + rel + "/" + fileName
}

func saveUploadedFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, src)
	return err
}

// ImageExtension 图片扩展名白名单（对应 MimeTypeUtils.IMAGE_EXTENSION）
var ImageExtension = []string{"bmp", "gif", "jpg", "jpeg", "png"}

// UploadAvatar 上传头像（对应 FileUploadUtils.upload(avatarPath, file, IMAGE_EXTENSION, true)：
// 仅允许图片、UUID 命名）
func UploadAvatar(baseDir string, file *multipart.FileHeader) (string, error) {
	originalFilename := file.Filename
	if len(originalFilename) > DefaultFileNameLength {
		return "", fmt.Errorf("上传的文件名最长%d个字符", DefaultFileNameLength)
	}
	if file.Size > DefaultMaxSize {
		return "", fmt.Errorf("上传的文件大小超出限制的文件大小！<br/>允许的文件最大大小是：%dMB！", DefaultMaxSize/1024/1024)
	}
	ext := Extension(originalFilename)
	if !checkAllowedExtension(ext, ImageExtension) {
		return "", fmt.Errorf("文件[%s]后缀[%s]不正确，请上传%s格式", originalFilename, ext, strings.Join(ImageExtension, ","))
	}
	uuid, err := identity.FastUUID()
	if err != nil {
		return "", err
	}
	fileName := fmt.Sprintf("%s/%s.%s", DatePath(), strings.ReplaceAll(uuid, "-", ""), ext)
	absPath := filepath.Join(baseDir, filepath.FromSlash(fileName))
	if err := os.MkdirAll(filepath.Dir(absPath), os.ModePerm); err != nil {
		return "", err
	}
	if err := saveUploadedFile(file, absPath); err != nil {
		return "", err
	}
	return accessPath(baseDir, fileName), nil
}

// CheckAllowDownload 校验是否允许下载（对应 FileUtils.checkAllowDownload）
func CheckAllowDownload(resource string) bool {
	if strings.Contains(resource, "..") {
		return false
	}
	return checkAllowedExtension(Extension(resource), DefaultAllowedExtension)
}

// StripPrefix 移除资源前缀（对应 FileUtils.stripPrefix）
func StripPrefix(resource string) string {
	return strings.TrimPrefix(resource, ResourcePrefix)
}

// Name 获取路径最后一段文件名（对应 FileUtils.getName）
func Name(filePath string) string { return path.Base(filePath) }
