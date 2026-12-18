package driver

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/storage/config"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var GO_LIMIT_COUNT = 20

type StorageHelper struct {
	st            Storage
	storageConfig *config.StorageConfig
}

// ReplaceEndPointInternal 将内网地址转换为外网地址
func (_this *StorageHelper) ReplaceEndPointInternal(in string) string {
	if provider := _this.storageConfig.Provider; provider == ProviderAli || provider == ProviderOss {
		return strings.ReplaceAll(
			in,
			"-internal.aliyuncs.com",
			".aliyuncs.com")
	}
	return in
}

// getStorageConfig
func (_this *StorageHelper) GetStorageConfig() *config.StorageConfig {
	return _this.storageConfig
}

func (_this *StorageHelper) GetCdnUrl() string {
	return _this.storageConfig.CdnProtocol + _this.storageConfig.CdnDomain
}

func (_this *StorageHelper) GetCdnDomain() string {
	return _this.storageConfig.CdnDomain
}

func (_this *StorageHelper) GetCdnProto() string {
	return util.If(
		_this.storageConfig.CdnProtocol == "",
		"https://",
		_this.storageConfig.CdnProtocol,
	)
}

func (_this *StorageHelper) GetRootDir() string {
	return _this.storageConfig.Root
}

func (_this *StorageHelper) GetBucketName() string {
	return _this.storageConfig.Bucket
}

func (_this *StorageHelper) GetInternal() bool {
	return _this.storageConfig.Internal.GetValue()
}

func (_this *StorageHelper) GetRegion() string {
	return _this.storageConfig.Region
}

func (_this *StorageHelper) GetHost() string {
	return _this.storageConfig.Host
}

func (_this *StorageHelper) GetCustomHost() string {
	host := _this.storageConfig.CustomHost
	if len(host) == 0 {
		host = _this.storageConfig.Host
	}
	return host
}

func (_this *StorageHelper) GetTmpRoot() string {
	return _this.storageConfig.TmpRoot
}

func (_this *StorageHelper) GetEndPoint() string {
	return strings.TrimPrefix(_this.storageConfig.Endpoint, "https://")
}

func (_this *StorageHelper) GetEndpointInternal() string {
	return strings.TrimPrefix(_this.storageConfig.EndpointInternal, "https://")
}

func (_this *StorageHelper) GetTmpPath() []string {
	return _this.storageConfig.TmpPath
}

func (_this *StorageHelper) GetPath() []string {
	return _this.storageConfig.Path
}

func checkObjectKey(objectFullName string) {
	// 如果objectFullName包含双斜杠，可能会导致文件无法下载和上传且不报错，所以这里预先检查打印日志
	if strings.Contains(objectFullName, "// ") {
		logger.Info(
			"please check！objectFullName {%s} contain // , it  Cause things to fail",
			objectFullName,
		)
	}
}

func (_this *StorageHelper) GetObject(key string) ([]byte, error) {
	return _this.st.GetObject(_this.storageConfig.Bucket, key)
}
func (_this *StorageHelper) GetFile(key string, localFile string) error {
	return _this.st.GetFile(_this.storageConfig.Bucket, key, localFile)
}

func (_this *StorageHelper) PutObject(key string, data []byte, metadata map[string]string) error {
	return _this.st.PutObject(_this.storageConfig.Bucket, key, data, metadata)
}

func (_this *StorageHelper) PutObjectWithMeta(key string, data []byte, metadata *Metadata) error {
	if metadata == nil {
		metadata = &Metadata{}
	}
	return _this.st.PutObjectWithMeta(_this.storageConfig.Bucket, key, data, metadata)
}

func (_this *StorageHelper) PutFile(key string, srcFile string, metadata map[string]string) error {
	return _this.st.PutFile(_this.storageConfig.Bucket, key, srcFile, metadata)
}

func (_this *StorageHelper) PutFileFromFile(
	key string,
	srcFile string,
	metadata map[string]string,
) error {
	return _this.st.PutObjectFromFile(_this.storageConfig.Bucket, key, srcFile, metadata)
}
func (_this *StorageHelper) PutFileWithMeta(key string, srcFile string, metadata *Metadata) error {
	return _this.st.PutFileWithMeta(_this.storageConfig.Bucket, key, srcFile, metadata)
}

func (_this *StorageHelper) ListObjects(prefix string) ([]Content, error) {
	resultList, err := _this.st.ListObjects(_this.storageConfig.Bucket, prefix)
	return resultList, err
}

func (_this *StorageHelper) DeleteObject(key string) error {
	return _this.st.DeleteObject(_this.storageConfig.Bucket, key)
}

func (_this *StorageHelper) BatchDeleteObject(fileList []string) (successList []string, err error) {
	return _this.st.BatchDeleteObject(_this.storageConfig.Bucket, fileList)
}

func (_this *StorageHelper) CopyObject(srcKey string, destKey string) error {
	return _this.st.CopyObject(_this.storageConfig.Bucket, srcKey, destKey)
}

func (_this *StorageHelper) SetObjectAcl(key string, acl StorageAcl) error {
	return _this.st.SetObjectAcl(_this.storageConfig.Bucket, key, acl)
}

const ACL_REQ_HEADER = "acl"

func GetOption(fileName string) map[string]string {
	metadata := make(map[string]string)
	if strings.HasSuffix(fileName, "info.plist") {
		metadata["mime"] = "application/json"
		metadata["Content-Encoding"] = "gzip"
		metadata[ACL_REQ_HEADER] = string(AclPrivate)
		return metadata
	}
	var noPublicFiles = "pptx?$"
	match, _ := regexp.MatchString(noPublicFiles, fileName)
	if match {
		metadata[ACL_REQ_HEADER] = string(AclPrivate)
	} else {
		metadata[ACL_REQ_HEADER] = string(AclPublicRead)
	}
	return metadata
}

func GetInfoPlistOption() map[string]string {
	metadata := make(map[string]string)
	metadata["mime"] = "application/json"
	metadata["Content-Encoding"] = "gzip"
	metadata["acl"] = string(AclPrivate)
	return metadata
}

func GetReadOption(fileName string) map[string]string {
	metadata := make(map[string]string)
	if strings.HasSuffix(fileName, "info.plist") {
		metadata["mime"] = "application/json"
		metadata["Content-Encoding"] = "gzip"
		metadata["acl"] = string(AclPublicRead)
		return metadata
	}
	metadata["acl"] = string(AclPublicRead)
	return metadata
}

func (_this *StorageHelper) IsObjectExist(key string) (bool, error) {
	return _this.st.IsObjectExist(_this.storageConfig.Bucket, key)
}

func (_this *StorageHelper) IsNotEmptyDirExist(key string) (bool, error) {
	return _this.st.IsNotEmptyDirExist(_this.storageConfig.Bucket, key)
}

func (_this *StorageHelper) GetDirToken(remoteDir string) map[string]any {
	return _this.st.GetDirToken(remoteDir)
}

func (_this *StorageHelper) GetDirToken2(remoteDir string) *StorageToken {
	token := _this.st.GetDirToken2(remoteDir)
	endpointUrl, err := url.Parse(token.EndPoint)
	if err != nil {
		logger.Error("parse endpoint url failed, %v", err)
		return token
	}
	port := endpointUrl.Port()
	schema := endpointUrl.Scheme
	token.EndPoint = endpointUrl.Hostname()
	if port == "" {
		if schema == "https" {
			token.Port = 443
		} else {
			token.Port = 80
		}
	} else {
		portInt, err := strconv.ParseInt(port, 10, 64)
		if err == nil {
			token.Port = portInt
		} else {
			logger.Error("parse port failed, %v", err)
		}
	}
	return token
}

func (_this *StorageHelper) GetDirTokenWithAction(
	remoteDir string,
	actions ...Action,
) (bool, *StorageToken) {
	return _this.st.GetDirTokenWithAction(remoteDir, actions...)
}

func (_this *StorageHelper) GetRemoteDirPath(remoteDir string) string {
	processedPath := remoteDir
	// 检查 processedPath 是否以 "/" 开头，如果没有则添加
	if !strings.HasPrefix(processedPath, "/") {
		processedPath = "/" + processedPath
	}
	// minio的接入域名不是直接指向Bucket的
	// if _this.storageConfig.Provider == ProviderMinio {
	// processedPath = "/" + _this.GetBucketName() + processedPath
	// }
	return processedPath
}

// expiredTime 秒
func (_this *StorageHelper) SignFile(remoteDir string, expiredTime int64) string {
	err, signUrl := _this.st.SignFile(remoteDir, expiredTime)
	if err != nil {
		logger.Error(
			"driver:%s SignFile key %s fail %s",
			_this.storageConfig.Provider,
			remoteDir,
			err.Error(),
		)
	}
	return signUrl
}

func (_this *StorageHelper) RemoteDirPathWithRoot(remoteDir string) string {
	rootDir := _this.GetRootDir()

	// 检查 remoteDir 是否已经以 rootDir 为前缀
	if !strings.HasPrefix(remoteDir, rootDir) {
		// 检查 remoteDir 是否以 "/" 开头，如果不是，则加上 "/"
		if !strings.HasPrefix(remoteDir, "/") {
			remoteDir = "/" + remoteDir
		}
		return rootDir + remoteDir
	}
	return remoteDir
}

// ViewUrlWithRemoteDir 返回完整的 URL
func (_this *StorageHelper) ViewUrlWithRemoteDir(remoteDir string) string {
	processedPath := _this.RemoteDirPathWithRoot(remoteDir)

	// 检查 processedPath 是否以 "/" 开头，如果没有则添加
	if !strings.HasPrefix(processedPath, "/") {
		processedPath = "/" + processedPath
	}

	return "https://" + _this.storageConfig.Host + processedPath
}

// 生成自定义的域名前缀 （目前有特殊用法，推荐使用ViewUrlWithRemoteDir函数）
func (_this *StorageHelper) ViewFileCustomUrl(remoteDir string) string {
	processedPath := _this.RemoteDirPathWithRoot(remoteDir)

	processedPath = _this.GetRemoteDirPath(processedPath)

	return "https://" + _this.GetCustomHost() + processedPath
}

func (_this *StorageHelper) ViewCdnUrlWithRemoteDir(remoteDir string) string {
	processedPath := _this.RemoteDirPathWithRoot(remoteDir)

	processedPath = _this.GetRemoteDirPath(processedPath)

	return _this.GetCdnUrl() + processedPath
}

// expiredTime 秒
func (_this *StorageHelper) SignFile2(bucket string, remoteDir string, expiredTime int64) string {
	err, signUrl := _this.st.SignFile2(bucket, remoteDir, expiredTime)
	if err != nil {
		logger.Error(
			"driver:%s SignFile key %s fail %s",
			_this.storageConfig.Provider,
			remoteDir,
			err.Error(),
		)
	}
	return signUrl
}

// expiredTime 秒
func (_this *StorageHelper) SignFileForDownload(
	remoteDir string,
	expiredTime int64,
	downloadName string,
) string {
	return _this.st.SignFileForDownload(remoteDir, expiredTime, downloadName)
}

func (_this *StorageHelper) SignFileWithCdn(
	bucket string,
	remoteDir string,
	expiredTime int64,
	ssl bool,
) string {

	err, signFileUrl := _this.st.SignFile2(bucket, remoteDir, expiredTime)
	if err != nil {
		logger.Error(
			"driver:%s SignFile key %s fail %s",
			_this.storageConfig.Provider,
			remoteDir,
			err.Error(),
		)
	}

	signUrl := strings.ReplaceAll(
		signFileUrl,
		_this.GetBucketName()+"."+_this.GetEndPoint(),
		_this.GetCdnDomain(),
	)
	if ssl {
		signUrl = strings.ReplaceAll(signUrl, "http://", "https://")
	}
	return signUrl
}

func (_this *StorageHelper) GetObjectMeta(key string) (*Content, error) {
	return _this.st.GetObjectMeta(_this.storageConfig.Bucket, key)
}

// 解冻，触发成功为true，否则为false
func (_this *StorageHelper) RestoreArchive(key string) (bool, error) {
	return _this.st.RestoreArchive(_this.storageConfig.Bucket, key)
}

// 是否为归档文件
func (_this *StorageHelper) IsArchive(key string) (bool, error) {
	return _this.st.IsArchive(_this.storageConfig.Bucket, key)
}

func (_this *StorageHelper) PutFileWithPart(
	key string,
	localFile string,
	meta *Metadata,
	partSize int64,
) error {
	if partSize == 0 || partSize < 100*1024 {
		partSize = 10 * 1024 * 1024
	}
	return _this.st.PutFileWithPart(
		_this.storageConfig.Bucket,
		key,
		localFile,
		meta,
		partSize,
	)
}

func (_this *StorageHelper) SetObjectMetaData(key string, metadata *Metadata) error {
	return _this.st.SetObjectMetaData(_this.storageConfig.Bucket, key, metadata)
}

func (_this *StorageHelper) FindM3u8(ossPath string) []string {
	contents, err := _this.ListObjects(ossPath)
	if err != nil {
		logger.Warn("list %s for %s err, %v", ossPath)
		return nil
	}
	startIndex := len(ossPath)
	var res []string
	for _, content := range contents {
		// fmt.Println(content.Key)
		name := content.Key
		subName := name[startIndex:]
		basename := filepath.Base(subName)
		if strings.HasSuffix(basename, ".m3u8") {
			res = append(res, content.Key)
		}
	}
	return res
}

// 后续由前端自己配置图片处理参数
func (_this *StorageHelper) ProcessResizeImage(filePath string) string {
	// 生成带处理参数的 URL
	switch _this.storageConfig.Provider {
	case ProviderAli, ProviderOss:
		return filePath + "?x-oss-process=image/resize,l_200"
	case ProviderEcloudObs, ProviderObs:
		return filePath + "?x-image-process=image/resize,l_200"
	default:
		return filePath
	}
}

// 迁移文件跨对象存储
func (_this *StorageHelper) MigrationFileObject(
	key string,
	targetHelper *StorageHelper,
	metadata *Metadata,
) error {
	localTmpFilePath := "/tmp/" + filepath.Base(key)
	// 从源头流式获取文件
	err := _this.GetFile(key, localTmpFilePath)
	if err != nil {
		return err
	}
	// 确保在函数结束时删除临时文件
	defer os.Remove(localTmpFilePath)
	// 流式上传文件到目标
	err = targetHelper.PutFileWithMeta(key, localTmpFilePath, metadata)
	return err
}

func (_this *StorageHelper) IsPublicAcl(key string) (bool, error) {
	return _this.st.IsPublicAcl(_this.storageConfig.Bucket, key)
}
