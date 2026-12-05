package controllers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"

	"ownblog/global"
)

const (
	maxUploadBytes = 5 << 20 // 5MB，前端会先压缩到 600KB 以下
)

// allowedImageTypes 白名单只有 jpg / png（用户明确要求）。
// 不收 gif（体积大、多是表情包）、不收 webp（链路未定）、不收 svg（能内嵌 script，存储型 XSS）。
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
}

// FileCreate 处理 POST /api/v1/admin/files/create（multipart/form-data）。
// v1 走后端中转：能校验、能记 files 表；单文件 >5MB 或日均 >50 次再改前端直传。
func FileCreate(c *gin.Context) {
	// 显式限制请求体，防止有人传 1GB 文件把内存撑爆
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBytes+1<<20)

	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 file 字段，或文件超过 5MB"})
		return
	}
	if fh.Size > maxUploadBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件不能超过 5MB"})
		return
	}

	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}
	defer f.Close()

	// 读前 512 字节判真实格式：绝不信任客户端给的 Content-Type 与扩展名
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}

	mime := http.DetectContentType(head[:n])
	ext, ok := allowedImageTypes[mime]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只支持 jpg / png 图片（当前识别为 " + mime + "）"})
		return
	}

	// key: {模块}/{yyyymm}/{uuid}.{ext}，不用原文件名
	now := time.Now().UTC()
	key := fmt.Sprintf("misc/%s/%s%s", now.Format("200601"), uuid.NewString(), ext)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	bucket := global.CONF.MinIO.PublicDB
	_, err = global.OSS.PutObject(ctx, bucket, key, f, fh.Size, minio.PutObjectOptions{
		ContentType:      mime,
		ContentEncoding:  "",
		DisableMultipart: fh.Size < 16<<20,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}

	url := objectURL(bucket, key)
	c.Header("Location", url)
	c.JSON(http.StatusCreated, gin.H{
		"key":      key,
		"url":      url,
		"mime":     mime,
		"size":     fh.Size,
		"filename": path.Base(fh.Filename),
	})
}

// objectURL 拼公开读地址。生产接入层或 CDN 换成对外域名只改这里。
func objectURL(bucket, key string) string {
	scheme := "http"
	if global.CONF.MinIO.UseSSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, global.CONF.MinIO.Endpoint, bucket, key)
}
