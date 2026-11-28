// Package controllers 控制器层。
// 本文件对应 Java 版 SysProfileController（个人信息）。
package controllers

import (
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"

	"ruoyi/app/Http/Middleware"
	"ruoyi/app/Infrastructure/fileutil"
	models "ruoyi/app/Models/System"
	auth "ruoyi/app/Services/Auth"
	services "ruoyi/app/Services/System"
	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/response"
	"ruoyi/config"
)

// SysProfileGet 个人信息（对应 profile：GET /system/user/profile）
func SysProfileGet(c *gin.Context) {
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()

	ajax := response.SuccessData(loginUser.User)
	ajax.With("roleGroup", userSvc.SelectUserRoleGroup(loginUser.User.UserName))
	ajax.With("postGroup", userSvc.SelectUserPostGroup(loginUser.User.UserName))
	ajax.WriteJson(c)
}

// SysProfileUpdate 修改个人信息（对应 updateProfile：PUT /system/user/profile）
func SysProfileUpdate(c *gin.Context) {
	var body models.SysUser
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError("个人信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	currentUser := loginUser.User
	currentUser.NickName = body.NickName
	currentUser.Email = body.Email
	currentUser.Phonenumber = body.Phonenumber
	currentUser.Sex = body.Sex

	userSvc := services.NewSysUserService()
	if currentUser.Phonenumber != "" && !userSvc.CheckPhoneUnique(currentUser) {
		response.ErrorMsg("修改用户'" + currentUser.UserName + "'失败，手机号码已存在").WriteJson(c)
		return
	}
	if currentUser.Email != "" && !userSvc.CheckEmailUnique(currentUser) {
		response.ErrorMsg("修改用户'" + currentUser.UserName + "'失败，邮箱账号已存在").WriteJson(c)
		return
	}
	rows, err := userSvc.UpdateUserProfile(currentUser)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if rows > 0 {
		// 更新缓存用户信息（对应 tokenService.setLoginUser）
		auth.TokenSvc.RefreshToken(loginUser)
		response.Success().WriteJson(c)
		return
	}
	response.ErrorMsg("修改个人信息异常，请联系管理员").WriteJson(c)
}

// SysProfileUpdatePwd 重置密码（对应 updatePwd：PUT /system/user/profile/updatePwd）
func SysProfileUpdatePwd(c *gin.Context) {
	var body struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		panic(exception.NewBizError("密码信息不完整"))
	}
	loginUser := middleware.GetLoginUser(c)
	userSvc := services.NewSysUserService()

	user, err := userSvc.SelectUserById(loginUser.UserId)
	if err != nil || user == nil {
		panic(exception.NewBizError("用户不存在"))
	}
	if !auth.Matches(body.OldPassword, user.Password) {
		response.ErrorMsg("修改密码失败，旧密码错误").WriteJson(c)
		return
	}
	if auth.Matches(body.NewPassword, user.Password) {
		response.ErrorMsg("新密码不能与旧密码相同").WriteJson(c)
		return
	}
	newPassword, err := auth.EncryptPassword(body.NewPassword)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	rows, err := userSvc.ResetUserPwd(loginUser.UserId, newPassword)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if rows > 0 {
		// 更新缓存用户密码 & 密码最后更新时间（对应 tokenService.setLoginUser）
		now := time.Now()
		loginUser.User.PwdUpdateDate = &now
		loginUser.User.Password = newPassword
		auth.TokenSvc.RefreshToken(loginUser)
		response.Success().WriteJson(c)
		return
	}
	response.ErrorMsg("修改密码异常，请联系管理员").WriteJson(c)
}

// SysProfileAvatar 头像上传（对应 avatar：POST /system/user/profile/avatar）
func SysProfileAvatar(c *gin.Context) {
	file, err := c.FormFile("avatarfile")
	if err != nil || file == nil {
		response.ErrorMsg("上传图片异常，请联系管理员").WriteJson(c)
		return
	}
	loginUser := middleware.GetLoginUser(c)
	avatarDir := filepath.Join(config.AppConfig().Ruoyi.Profile, "avatar")
	avatar, err := fileutil.UploadAvatar(avatarDir, file)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	userSvc := services.NewSysUserService()
	rows, err := userSvc.UpdateUserAvatar(loginUser.UserId, avatar)
	if err != nil {
		panic(exception.NewBizError(err.Error()))
	}
	if rows > 0 {
		// 删除旧头像文件（对应 FileUtils.deleteFile(profile + stripPrefix(oldAvatar))）
		if oldAvatar := loginUser.User.Avatar; oldAvatar != "" {
			_ = os.Remove(config.AppConfig().Ruoyi.Profile + fileutil.StripPrefix(oldAvatar))
		}
		loginUser.User.Avatar = avatar
		auth.TokenSvc.RefreshToken(loginUser)
		response.Success().With("imgUrl", avatar).WriteJson(c)
		return
	}
	response.ErrorMsg("上传图片异常，请联系管理员").WriteJson(c)
}
