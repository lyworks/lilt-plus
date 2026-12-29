# Lilt Plus 项目状态

核对于 2026-12-30。

## 当前版本

- [Plus 0.8.2](https://github.com/lyworks/lilt-plus/releases/tag/lilt-plus-v0.8.2) 已发布。标签 `lilt-plus-v0.8.2` 指向 `c39a446`，同步 Lilt 主线 `4b7a61a`，使用仓库随附的 MyGo beta.17。
- 菜单栏歌词接入新的窗口刷新路径，保留滚动、扫光、悬停四键和触控板轻点。上游新增的在线播放记录同步默认开启，可在「设置 → 播放与音质」关闭。

## 验证

- MyGo vet、菜单栏专项测试和模拟窗口内存对照通过。全量测试中搜索撤销菜单和播放页信号读取共 6 项失败，均在同机纯上游复现。排除这 6 项后其余测试通过。
- 禁用 Go 模块下载并用空模块缓存构建 macOS ARM64 与 Windows x64。两端整包以及从 0.7.1、0.7.2、0.8.1 升级的增量包验签通过，15 个公开文件与本地一致。[发布任务](https://github.com/lyworks/lilt-plus/actions/runs/52562824328)
- 隔离的 Mac 0.8.1 客户端通过 GitHub 更新源下载、验签并安装 0.8.2，替换后的代码签名和应用 ID 校验通过。Windows 实机升级待验证。
