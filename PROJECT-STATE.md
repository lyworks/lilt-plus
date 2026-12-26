# Lilt Plus 项目状态

核对于 2026-12-26。

## 当前版本

- Plus 0.8.1 已正式发布。标签 `lilt-plus-v0.8.1` 指向 `69f6a3a`，同步 Lilt 0.8.1 后的主线 `fd90424`，使用仓库随附的 MyGo `v1.0.0-beta.15`。[GitHub Release](https://github.com/lyworks/lilt-plus/releases/tag/lilt-plus-v0.8.1)
- 此次同步保留菜单栏歌词、扫光、滚动、悬停四键、触控板轻点和原生渲染选项。应用标识、配置、缓存和签名更新渠道保持兼容。

## 验证

- MyGo vet 通过。全量测试的 6 项失败在同机纯上游 `fd90424` 复现，涉及搜索撤销菜单和播放页未跟踪的信号读取。排除这 6 项后其余测试通过。
- 禁用 Go 模块下载并使用空模块缓存完成 macOS ARM64 和 Windows x64 构建。两端签名整包以及 0.7.1、0.7.2 的增量包均已验签。GitHub 公开资产与本地内容校验一致。[发布任务](https://github.com/lyworks/lilt-plus/actions/runs/51928243723)
- 隔离的 Mac 0.7.2 应用通过默认 GitHub 更新源下载并验签 0.8.1 增量包，退出后成功替换，应用 ID 和代码签名校验通过。Windows 实机升级待验证。
