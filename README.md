# Lilt Plus

Lilt Plus 是 [Lilt（Amamiya23/Lilt）](https://github.com/Amamiya23/Lilt) 的独立派生版本，由 Ly 维护，基于上游 v0.6.1，重点优化 macOS 菜单栏歌词及播放交互。

本项目保留上游的 Go 原生界面、播放器和 QQ 音乐服务接入。Plus 可与原版独立安装，采用独立应用标识与配置目录。

## Plus 新增功能

- macOS 菜单栏实时歌词、连续滚动和逐字扫光（普通歌词按时间估算）。
- 鼠标悬停显示上一首、播放/暂停、下一首和喜欢按钮。
- 可调歌词字号、区域宽度及自动宽度。
- 可选原生图层及 Core Animation 系统驱动动画（实验性功能）。
- 渲染暂不可用时自动回退、重试与恢复，保留用户设置。
- 独立缓存目录及独立的 GitHub 签名更新渠道，避免原版覆盖 Plus。

## 当前状态

- 本分支源码版本 0.6.2，基于上游 v0.6.1；已通过内部模块回归测试及 Apple Silicon Mac 本地构建与实机验收。实际发布状态以本仓库 Release 为准。
- 已修复：菜单栏播放、暂停及收藏按钮无法通过触控板轻触正常操作的问题。
- Plus 菜单栏功能面向 macOS；Windows x64 已通过交叉编译，尚未进行 Windows 真机验收。
- 0.6.2 接入独立签名 OTA 更新；旧版预发行客户端需手动安装支持 OTA 的版本。完整升级流程仍待实际验证，详见 [项目状态](PROJECT-STATE.md)。

## 上游项目功能

![上游 Lilt 界面截图](assets/image.png)

- QQ / 微信扫码登录
- 每日推荐、个性化歌曲货架、推荐歌单、排行榜、我的歌单
- 已购单曲与数字专辑
- 搜索单曲、歌手、专辑，支持搜索联想
- 在线播放受支持的音乐，支持 Hi-Res FLAC 音源与自动音质降级
- LRC 歌词与同步翻译，正在播放页的「律动」视图与歌曲评论
- macOS 刘海播放器：在屏幕顶部刘海处显示迷你播放器，悬停展开
- 音量平衡模式，减小不同歌曲之间的音量差异
- 桌面歌词：拖拽定位、锁定后鼠标穿透；Linux Wayland 支持 layer-shell 定位

> 未登录可浏览和播放 QQ 允许匿名收听的歌曲。左下角「登录 QQ 音乐」可选择使用手机 QQ 或微信扫码。会员与版权权限由 QQ 音乐服务决定。

## 构建

需要 Go 1.27.3+，无需 C 工具链。

依赖已固定在 `vendor/`；更新依赖后运行 `go mod vendor`。

```bash
go tool mygo dev     # 开发模式运行
go tool mygo build -platform darwin/arm64   # Apple Silicon Mac，打包到 build/plus/
go test -count=1 ./internal/...             # 运行回归测试
go tool mygo vet .
```

## 致谢

- [Lilt / Amamiya23](https://github.com/Amamiya23/Lilt)：原始 QQ 音乐客户端及其贡献者。
- [MyGo](https://github.com/egoist/mygo)：原生 UI 与应用框架
- [mygo-cloudmusic](https://github.com/egoist/mygo-cloudmusic)：网易云原生界面与播放器
- [qq-music-api](https://github.com/Rain120/qq-music-api)：提供登陆、个人内容获取、歌曲播放等
- [Linux DO](https://linux.do/) 社区

**本项目与 QQ 音乐官方无关，音乐版权归各权利人所有。**

## 许可证

[AGPL-3.0](LICENSE)。保留原项目许可证及 [第三方声明](THIRD_PARTY_NOTICES.md)。

本派生版本于 2026-12-04 整理发布说明，修改内容见上述 Plus 新增功能与 Git 提交记录。
