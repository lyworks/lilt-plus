# Lilt Plus

Lilt Plus 是 [Lilt（Amamiya23/Lilt）](https://github.com/Amamiya23/Lilt) 的独立派生版本，由 Ly 维护，基于上游 Lilt main，重点优化 macOS 菜单栏歌词及播放交互。

本项目保留上游的 Go 原生界面、播放器和 QQ 音乐服务接入。Plus 可与原版独立安装，采用独立应用标识与配置目录。

> **本项目与 QQ 音乐官方无关，音乐版权归各权利人所有。**

## Plus 新增功能

- macOS 菜单栏实时歌词、连续滚动和逐字扫光（普通歌词按时间估算）。
- 鼠标悬停显示上一首、播放/暂停、下一首和喜欢按钮。
- 可调歌词字号、区域宽度及自动宽度。
- 可选原生图层及 Core Animation 系统驱动动画（实验性功能）。
- 渲染暂不可用时自动回退、重试与恢复，保留用户设置。
- 独立缓存目录及独立的 GitHub 签名更新渠道，避免原版覆盖 Plus。

## 当前状态

- 当前上游基准为 Lilt 0.8.3 后的主线 `5400334` 与 MyGo beta.19。Plus 版本见 [mygo.json](mygo.json)，同步与验收记录见 [项目状态](PROJECT-STATE.md)。
- Plus 菜单栏歌词面向 macOS。下载已发布版本请查看 [Lilt Plus Release](https://github.com/lyworks/lilt-plus/releases)。
- Plus 使用独立签名 OTA 更新。旧版预发行客户端需要先手动安装支持 OTA 的版本。

## 上游项目功能

![上游 Lilt 界面截图](assets/screenshots/desktop-home.webp)

- QQ / 微信扫码登录、手机号短信登录
- 按场景和曲风选择电台，跨设备同步 QQ 音乐最近播放记录
- 每日推荐、个性化歌曲、推荐歌单、歌单广场、排行榜、我的歌单
- 搜索单曲、歌手、专辑，支持搜索联想
- 在线播放受支持的音乐，支持音质切换
- 本地音乐导入及播放、歌曲批量操作和持久化下载队列
- 音量平衡模式，减小不同歌曲之间的音量差异
- 外部歌词：桌面歌词、Windows任务栏歌词、macOS 刘海屏歌词

> 未登录可浏览和播放 QQ 允许匿名收听的歌曲。左下角「登录 QQ 音乐」可选择使用手机 QQ 或微信扫码。会员与版权权限由 QQ 音乐服务决定。

> **macOS 用户提示**　Lilt 恢复登录时，系统可能会请求访问钥匙串。确认应用来源可信后，可输入 Mac 登录密码并点击「始终允许」。由于使用临时签名，更新后可能需要重新授权。

## 构建

需要 Go 1.27.3+。`vendor/` 已包含固定版本的依赖及本地补丁。桌面端无需 C 工具链。构建 Android 试用版还需要 Android SDK、NDK 和 JDK，可通过 Android Studio 安装。未配置签名时，MyGo 使用调试密钥签名。

更新依赖或运行 `go mod vendor` 后，必须在项目根目录运行 `go run ./scripts/vendor-patches apply`，重建 `vendor/` 并重新应用 MyGo 和 FLAC 补丁，否则可能编译失败。只读校验用 `go run ./scripts/vendor-patches check`。详见[本地补丁说明](patches/README.md)。

```bash
go tool mygo dev                                             # 开发模式运行
go tool mygo build                                           # 构建当前平台到 build/plus/
go tool mygo build -skip-installer -platform windows/amd64   # Windows 仅生成可执行文件（跳过 NSIS 安装包）
go tool mygo build -platform darwin/arm64,linux/amd64        # 指定目标平台（支持 windows/darwin/linux 的 amd64/arm64）
go test ./internal/...                                       # 运行测试
go tool mygo vet .                                           # 静态检查
```

> 说明：Windows 完整安装器需要 NSIS（Windows 上构建会自动下载，Linux 交叉构建需先安装 `nsis`）；macOS 的 `.dmg` 打包与签名需在 macOS 环境下执行。

## 致谢

- [Lilt / Amamiya23](https://github.com/Amamiya23/Lilt)：原始 QQ 音乐客户端及其贡献者。
- [MyGo](https://github.com/egoist/mygo)：原生 UI 与应用框架
- [mygo-cloudmusic](https://github.com/egoist/mygo-cloudmusic)：网易云原生界面与播放器
- [qq-music-api](https://github.com/Rain120/qq-music-api)：提供登陆、个人内容获取、歌曲播放等
- [Linux DO](https://linux.do/) 社区

## 许可证

[AGPL-3.0](LICENSE)。保留原项目许可证及 [第三方声明](THIRD_PARTY_NOTICES.md)。

本派生版本于 2026-12-04 整理发布说明，修改内容见上述 Plus 新增功能与 Git 提交记录。
