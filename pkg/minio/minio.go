package minio

import (
	"context"
	"fmt"
	"io"
	"kama_chat_server/internal/config"
	"kama_chat_server/pkg/zlog"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var minioClient *minio.Client
var bucketName string
var endpoint string
var useSSL bool

// InitMinio 初始化 MinIO 客户端
func InitMinio() {
	conf := config.GetConfig().MinioConfig
	endpoint = conf.Endpoint
	accessKeyID := conf.AccessKeyID
	secretAccessKey := conf.SecretAccessKey
	useSSL = conf.UseSSL
	bucketName = conf.BucketName
	location := conf.Location

	var err error
	// 初始化 MinIO 客户端对象
	minioClient, err = minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		zlog.Fatal("MinIO connection failed: " + err.Error())
	}

	// 检查 Bucket 是否存在，不存在则创建
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		zlog.Fatal("Check bucket exists failed: " + err.Error())
	}
	if !exists {
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{Region: location})
		if err != nil {
			zlog.Fatal("Create bucket failed: " + err.Error())
		}
		zlog.Info("Successfully created bucket: " + bucketName)

		// 设置 Bucket 策略为公开只读 (为了前端直接访问)
		// 注意: 生产环境应谨慎使用，建议使用 Presigned URL 或 Nginx 代理鉴权
		policy := fmt.Sprintf(`{
			"Version": "2012-10-17",
			"Statement": [
				{
					"Effect": "Allow",
					"Principal": {"AWS": ["*"]},
					"Action": ["s3:GetObject"],
					"Resource": ["arn:aws:s3:::%s/*"]
				}
			]
		}`, bucketName)
		if err := minioClient.SetBucketPolicy(ctx, bucketName, policy); err != nil {
			zlog.Error("Set bucket policy failed: " + err.Error())
		}
	}
	zlog.Info("MinIO initialized successfully")
}

// PutObject 上传文件
// objectName: 文件名
// reader: 文件流
// objectSize: 文件大小
// contentType: 文件类型
func PutObject(objectName string, reader io.Reader, objectSize int64, contentType string) (string, error) {
	ctx := context.Background()
	_, err := minioClient.PutObject(ctx, bucketName, objectName, reader, objectSize, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return "", err
	}

	// 返回完整的访问 URL
	protocol := "http"
	if useSSL {
		protocol = "https"
	}
	// 拼接 URL: http://endpoint/bucket/objectName
	// 注意: 这里的 endpoint 应该是前端可访问的地址。如果 MinIO 运行在 Docker 内部，endpoint 配置为内部 IP，前端可能无法访问。
	// 这里假设配置文件中的 endpoint 是外部可访问的 (或者经过 Nginx 代理的)。
	fileURL := fmt.Sprintf("%s://%s/%s/%s", protocol, endpoint, bucketName, objectName)

	// 对 objectName 进行 URL 编码处理，防止特殊字符导致 URL 错误
	// 不过 PutObject 通常要求 objectName 是干净的。
	// 这里直接拼接。

	return fileURL, nil
}

// GetPresignedURL 获取预签名 URL (如果 Bucket 不是公开的)
func GetPresignedURL(objectName string, expiry time.Duration) (string, error) {
	ctx := context.Background()
	reqParams := make(url.Values)
	presignedURL, err := minioClient.PresignedGetObject(ctx, bucketName, objectName, expiry, reqParams)
	if err != nil {
		return "", err
	}
	return presignedURL.String(), nil
}
