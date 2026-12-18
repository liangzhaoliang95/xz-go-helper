# xz-go-helper

xz-go-helper 是一个 Go 工具库，提供通用数据处理、服务端组件、对象存储、文档和音视频工具。所有包共用一个模块和版本，按需导入即可。

## 安装

从 `v0.1.1` 起，需要 Go 1.27.5 或更高版本。在已有 `go.mod` 的项目中安装要用的包。以下示例使用 `time_util` 格式化毫秒时间戳。

```bash
go get github.com/liangzhaoliang95/xz-go-helper/support/time_util@v0.1.1
```

```go
package main

import (
    "fmt"
    "time"

    "github.com/liangzhaoliang95/xz-go-helper/support/time_util"
)

func main() {
    fmt.Println(time_util.GetTimeStr(time.Now().UnixMilli()))
}
```

下方表格中的包路径都以 `github.com/liangzhaoliang95/xz-go-helper/` 为前缀。可以点击包名看源码，也可以在项目中用 `go doc` 查看函数签名。

```bash
go doc github.com/liangzhaoliang95/xz-go-helper/support/time_util.GetTimeStr
```

## 能力索引

- [通用工具与数据处理](#通用工具与数据处理)
- [数据库、缓存与并发](#数据库缓存与并发)
- [HTTP 与服务运维](#http-与服务运维)
- [对象存储与云服务](#对象存储与云服务)
- [文档、图表与媒体](#文档图表与媒体)
- [接入示例与运行依赖](#接入示例与运行依赖)

### 通用工具与数据处理

| 需要做什么 | 包 | 常用入口 |
| --- | --- | --- |
| 读取本地或远端配置，判断运行环境，读取工作目录中的版本文件 | [`support`](support/) | `GetConfig`、`GetConfigFromServer`、`IsDev`、`GetVersion` |
| 格式化时间戳，计算日、周、月的日期范围 | [`support/time_util`](support/time_util/) | `GetTimeStr`、`NowMs`、`GetTodayZeroTime`、`GetWeekDays` |
| JSON 编解码、格式化和控制 HTML 转义 | [`support/json_util`](support/json_util/) | `JsonMarshal`、`JsonUnmarshal`、`Prettify`、`JsonMarshalRemoveSpecialHtmlEscape` |
| 集合比较、查找，泛型 Map 取值、Set 和切片分组 | [`support/collection`](support/collection/)、[`_map`](support/collection/_map/)、[`_set`](support/collection/_set/)、[`_slice`](support/collection/_slice/) | `SliceIntEquals`、`Map.GetInt`、`New`、`Partition` |
| 将带父子关系的列表组织成树，并对节点排序 | [`support/collection/tree`](support/collection/tree/) | `BuildTreeWithUniqueKey`、`SortTree` |
| 基础类型转换、默认值判断、整数集合运算 | [`support/ptypes`](support/ptypes/)、[`support/ptypes/intset`](support/ptypes/intset/) | `BoolStr`、`CompareValue`、`Union`、`Intersection` |
| 用小端序打包整数、字符串、键值字段 | [`support/pack`](support/pack/) | `PackUint32`、`PackString`、`PackExtra` |
| 判断手机号、邮箱和 MD5 字符串格式 | [`support/regexp`](support/regexp/) | `IsMobile`、`IsEmail`、`IsMd5` |
| 文件操作、Gzip 解压、图片缩放、字符串和 UUID 工具 | [`support/util`](support/util/) | `CopyFile`、`Ungzip`、`ChangeImageSize`、`String2Clusters`、`GenUUID` |
| 汉字转拼音、生成拼音首字母 | [`support/util/pinyin`](support/util/pinyin/) | `GetPinyin`、`ConvertAbbreviationChinese` |
| 生成测试用口令字符串 | [`support/passwd`](support/passwd/) | `GenPasswdNum`、`GenPasswdMix`，随机源为 `math/rand` |
| 读写兼容既有格式的 AES-CBC 数据，做 RSA 签名、HMAC、摘要或 Base64 编解码 | [`support/crypt`](support/crypt/) | `CommonEncrypt`、`SignData`、`VerifySignature`、`HmacSha256`、`EncodeBase64` |
| 生成请求签名、校验 URL 参数签名 | [`support/pauth`](support/pauth/) | `GetSign`、`NewAppKeySignClient`、`CheckSign` |

### 数据库、缓存与并发

| 需要做什么 | 包 | 常用入口 |
| --- | --- | --- |
| 连接 MySQL 或达梦，获取 GORM 或 sqlx 连接 | [`support/database`](support/database/) | `Init`、`InitConnection`、`GetConnection`、`GetSqlxConnection`、`CustomizeExternalDB` |
| 使用 Redis 读写键值、管理带过期时间的锁 | [`support/redis`](support/redis/) | `InitRedis`、`GetRedisClient`、`Lock`、`ReleaseLock` |
| 使用 RabbitMQ 生产或消费消息，管理 vhost | [`support/rabbitmq`](support/rabbitmq/) | `NewAMQPGroup`、`StartMixedMode`、`SendMessage`、`EnsureVHost` |
| 在单进程内限制并发、使用协程池或并发队列 | [`support/concurrent`](support/concurrent/) | `NewGoLimit`、`NewPool`、`Queue` |
| 通过 Redis 跨进程限制并发任务，查询超时任务 | [`support/concurrency`](support/concurrency/) | `NewConcurrencyLimiter`、`AddTask`、`GetTimeoutTasks`、`RemoveTask` |
| 启动带 panic 恢复的 goroutine | [`support/safe`](support/safe/) | `Safego`、`SafegoFinally` |
| 按固定间隔或预设间隔重试 | [`support/util/retry`](support/util/retry/) | `Retry`、`Do` |
| 通过数据库注册工作节点，生成雪花 ID | [`support/sony_flake_util`](support/sony_flake_util/) | `RegisterWithProvider`、`GenShortSnowflakeId` |

### HTTP 与服务运维

| 需要做什么 | 包 | 常用入口 |
| --- | --- | --- |
| 通过 GitHub 或 GitLab 查询分支、检查基线、读取仓库文件，GitLab 另支持构建标签检查 | [`support/gitapi`](support/gitapi/) | `Config.Open`、`BranchHead`、`ContainsBase`、`BuildTag`、`File` |
| 查询 GitLab 项目、提交和分支，管理分支保护 | [`support/gitlab`](support/gitlab/) | `NewClient`、`ListProjects`、`GetCommitsBetweenTags`、`ProtectBranch` |
| 企业微信登录、用户和部门查询 | [`support/workwechat`](support/workwechat/) | `NewClient`、`GetAccessToken`、`GetUserInfo`、`GetDepartmentList` |
| 封装 Gin 控制器、绑定和校验参数、统一 JSON 响应、恢复 panic | [`gin_server/app`](gin_server/app/) | `WrapGinController`、`BindAndValid`、`Begin`、`WithResponseFormatter`、`EndJSON`、`Recovery` |
| 为 Gin 路由校验请求签名、记录废弃接口调用，或创建 Kratos HTTP 服务 | [`gin_server/app`](gin_server/app/) | `CheckSign`、`DeprecatedAPI`、`InitHttpServer` |
| 发起 HTTP 请求、下载文件或获取远端文件大小 | [`support/http_util`](support/http_util/) | `Get`、`Post`、`Down2File`、`Down2Memory`、`GetRemoteFileSize` |
| 接入已有代码使用的 HTTP 工具与附件类型 | [`support/util/http_util`](support/util/http_util/) | `Request`、`PlasoPost`、`AttachMentRequest` |
| 通过泛型接收 HTTP 响应，构造查询参数或对接既有服务协议 | [`support/httpClient`](support/httpClient/)、[`inner`](support/httpClient/inner/)、[`webSDK`](support/httpClient/webSDK/) | `HttpGet`、`HttpPost`、`StructToQueryParams`、`inner.Get`、`webSDK.Rest` |
| 在 Gin 接入 Kratos 中间件、日志和元数据 | [`support/gin_extend/kratosmw`](support/gin_extend/kratosmw/)、[`support/metadata`](support/metadata/) | `Middlewares`、`ServerLogging`、`ServerMetadata`、`metadata.New` |
| 注册 Gin 健康检查，探测 Redis 或 MySQL | [`support/health_check`](support/health_check/) | `Healthz`、`CheckRedis`、`CheckMysql` |
| 注册 pprof 路由和采集入口 | [`support/gin_extend/monitor`](support/gin_extend/monitor/) | `RegisterRouterForProfiling`、`RegisterNotifyForProfiling` |
| 设置日志等级、写入日志文件 | [`support/logger`](support/logger/) | `SetLogLevel`、`SetLogFile`、`GetLogger`、`StartLogCleanupLoop` |
| 初始化 OpenTelemetry 全局 TracerProvider | [`support/tracer`](support/tracer/) | `Init`，当前配置使用空导出器 |
| 监听进程退出信号、获取停止通知 | [`support/grace_stop`](support/grace_stop/) | `MonitorStop`、`GetStopChan`、`RegisterShutdown`、`Trigger`、`Wait` |
| 用本地 XDB 查询 IP 所在地区和运营商 | [`support/ip2region`](support/ip2region/) | `NewIp2RegionUtil`、`NewIp2RegionUtilWithLayout`、`GetRegion` |
| 根据 kubeconfig 创建客户端、管理 Job 和查询 Pod 状态 | [`support/k8s_tool`](support/k8s_tool/) | `InitK8sWrapClientFromFile`、`GetK8sWrapClient`、`CreateJob`、`GetPodStatusByJob` |

GitHub 的 `BuildTag` 不再分页遍历标签，调用会返回可用 `errors.Is(err, errors.ErrUnsupported)` 识别的错误。请在构建 Agent 上使用 Git 检查标签。GitLab 继续按前缀查询最新一条标签。

`support/http_util` 的下载接口会校验 HTTPS 证书，使用私有证书时需要让运行环境信任签发机构。旧版 `support/util/http_util` 的 `HttpGet`、`HttpGetFile`、`Down` 和 `HttpPost` 遇到非 2xx 响应会返回错误。

### 对象存储与云服务

| 需要做什么 | 包 | 常用入口 |
| --- | --- | --- |
| 上传、下载、列出对象或生成预签名 URL | [`support/storage`](support/storage/)、[`config`](support/storage/config/)、[`driver`](support/storage/driver/) | `InitStorageHelper`、`StorageConfig`、`PutObject`、`GetObject`、`SignFile` |
| 管理多个对象存储配置，按名称或 ID 查找 | [`support/storage/manager`](support/storage/manager/) | `InitCloudyManager`、`GetUseOssHelperByName`、`GetUseOssHelperById` |
| 生成阿里云直播推流和拉流地址、管理直播流 | [`support/aliyun`](support/aliyun/) | `NewAliLiveClient`、`GenAliPushPullUrlInfo`、`DescribeLiveStreamState` |
| 查询阿里云产品配额 | [`support/aliyun/quota`](support/aliyun/quota/) | `InitAliQuotaHelper`、`GetEipQuota`、`GetProductQuota` |
| 提交腾讯云语音识别任务，查询结果 | [`support/tencent`](support/tencent/) | `GetTxCloudApiClient`、`SendAudio2TextRequest`、`GetAudio2TextResult` |
| 验证腾讯云验证码票据 | [`support/captcha_check_tool`](support/captcha_check_tool/) | `InitCaptureClient`、`GetCaptureClient`、`CheckCaptureTicket` |
| 发送阿里云短信验证码或模板消息 | [`support/sms_tool`](support/sms_tool/) | `InitAliyunSmsClient`、`SendSms`、`SendSmsMessage` |
| 通过 SMTP 发送邮件 | [`support/email_tool`](support/email_tool/) | `InitEmailToolClient`、`SendEmail` |
| 给企业微信机器人发 Markdown 消息 | [`support/util/notify_qywx`](support/util/notify_qywx/) | `GetMarkDownMsg`、`SendNotify` |
| 生成支付宝网页支付链接或预创建二维码 | [`support/pay_tool`](support/pay_tool/) | `NewPayClient`、`GenPayUrl`、`TradePreCreate` |

目录操作将 `src` 和 `src/` 视为同一个目录，均不匹配 `src-backup/`。需要按任意前缀查询时用 `ListObjects`。上传或移动到桶根目录时，空目标目录生成的对象键为 `a.txt`，显式传入 `/` 则生成 `/a.txt`。空目录前缀会匹配整个桶，调用 `DeleteFolder` 前请确认范围。

批量操作允许部分成功，返回的错误包含失败对象，可用 `errors.Is` 检查具体原因。移动对象时，只有复制成功且指定的 ACL 设置成功后才删除源对象。设置 ACL 失败时，目标副本可能已经存在。MinIO 驱动的 `SetObjectAcl` 返回 `errors.ErrUnsupported`。

### 文档、图表与媒体

| 需要做什么 | 包 | 常用入口 |
| --- | --- | --- |
| 创建 Word 文档，添加文本、图片和表格，或转换 Markdown 和 PDF | [`support/docx`](support/docx/) | `NewDocxHelper`、`WriteDocx`、`Md2DocxByFile`、`LoadParsePdf` |
| 创建 Excel 工作簿和多个工作表，按行写入数据 | [`support/excel`](support/excel/) | `InitCreateExcel`、`SetCellValueRow`、`NumberToLetters` |
| 生成柱状图并输出图片 | [`support/charts`](support/charts/) | `NewBarChartsHelper`、`Save2Img` |
| 读取本地或远程图片的宽高 | [`support/image_tool`](support/image_tool/) | `GetImgInfo`、`GetImgInfoFromUrl` |
| 解析、拼接 M3U8 播放列表，生成录制元数据 | [`support/media`](support/media/) | `NewM3u8Parser`、`NewM3u8Generator`、`NewInfoPlist` |
| 转码音视频和 M3U8、截取视频封面 | [`support/ffmpeg_tool`](support/ffmpeg_tool/) | `NewVideoTranscode`、`NewAudioTranscode`、`NewM3u8Transcode`、`CaptureCover` |
| 获取各平台上的 Shell 和外部程序路径 | [`support/bash_tool`](support/bash_tool/) | `GetBashTool`、`GetTranscodeTool`、`GetPandocTool`、`GetGhostScriptTool` |

## 接入示例与运行依赖

### Gin JSON 接口

使用 `Begin` 初始化请求信息，使用 `EndJSON` 输出响应，使用 `Recovery` 将处理函数的 panic 转成错误响应。普通控制器无需数据库，调用 `GetDbIns` 前才需要初始化或注入数据库连接。

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/liangzhaoliang95/xz-go-helper/gin_server/app"
)

func main() {
	router := gin.New()
	router.Use(app.Begin, app.EndJSON, app.Recovery)
	router.GET("/ping", app.WrapGinController(func(ctx *app.CoreContext) {
		ctx.SetOk(gin.H{"message": "pong"})
	}))
	log.Fatal(router.Run(":8080"))
}
```

可在需要验签的路由上挂载 `CheckSign`，通过回调按应用 ID 查询密钥。需要提示旧接口迁移时，挂载 `DeprecatedAPI` 并填写替代接口。

### 用 MinIO 上传对象

`InitStorageHelper` 支持阿里云 OSS（`ali`）、移动云对象存储（`ecloudObs`）和 MinIO（`minio`）。各后端支持的操作以其驱动实现为准。下面的示例从环境变量读取已创建的 Bucket、带协议的 Endpoint 和访问凭据。

```go
package main

import (
	"log"
	"os"

	"github.com/liangzhaoliang95/xz-go-helper/support/storage"
	storageconfig "github.com/liangzhaoliang95/xz-go-helper/support/storage/config"
)

func main() {
	client, err := storage.InitStorageHelper(&storageconfig.StorageConfig{
		Provider:        "minio",
		Endpoint:        os.Getenv("MINIO_ENDPOINT"),
		Bucket:          os.Getenv("MINIO_BUCKET"),
		AccessKeyId:     os.Getenv("MINIO_ACCESS_KEY"),
		AccessKeySecret: os.Getenv("MINIO_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := client.PutObject("examples/hello.txt", []byte("hello"), nil); err != nil {
		log.Fatal(err)
	}
}
```

### 初始化外部依赖

- **数据库、缓存和消息队列**需要可连接的服务。`database.Init` 还会注册雪花 ID 工作节点。`redis.InitRedis` 的 `Db` 使用数字字符串，例如 `"0"`。Kubernetes 功能需要 kubeconfig 及相应资源权限。
- **支付宝、短信、语音识别、邮件和机器人通知**由调用方提供对应服务的配置和凭据。支付宝通过 `NewPayClient(Config)` 设置应用 ID、应用私钥、支付宝公钥、通知 URL 和订单标题，启用接口内容加密时填写 `AESKey`。
- **外部程序**用于音视频转码、Markdown 转 Word 和 PDF 转图片，分别依赖 FFmpeg、Pandoc 和 Ghostscript。Markdown 转 Word 还会从进程工作目录读取 [`default-style.docx`](support/docx/default-style.docx)。程序路径按平台在 [`support/bash_tool`](support/bash_tool/) 中定义，接入时请核对部署环境。
- **本地 IP 归属地查询**需要自行准备 XDB 数据库文件，并将路径传给 `NewIp2RegionUtil`。
- **HTTP 下载与 AES 兼容接口**有固定行为。`Down2File` 和 `Down2Memory` 跳过 TLS 证书校验，`CommonEncrypt` 选用 AES-CBC 时使用固定 IV。

## 发布新版本

在准备发布的分支上运行 `make tag`。命令会把 `version.json` 的补丁号加一，提交版本文件，推送当前分支与附注标签，并为 GitHub 仓库创建 Release。如果上一次推送或创建 Release 失败，重新运行会继续发布同一个版本。

运行环境需要 Python 3 和远端推送权限。发布到 GitHub 还需要安装 GitHub CLI 并运行 `gh auth login`。默认远端为 `origin`，可通过 `RELEASE_REMOTE` 指定其他远端。

例如，发布 `v0.1.2` 后，其他项目可安装 Gin 组件。

```bash
go get github.com/liangzhaoliang95/xz-go-helper/gin_server/app@v0.1.2
```

## 许可证

本项目原创代码采用 [Apache License 2.0](LICENSE)。第三方代码和资源遵循各自的许可条款。
