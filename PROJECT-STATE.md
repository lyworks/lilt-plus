# Lilt Plus 项目状态

核对于 2026-12-20。

## 当前版本

- Plus 0.7.2 已正式发布。发布提交 `cd88c6e` 同步上游 Lilt main 的 `f24d030`，使用仓库随附的 MyGo `v1.0.0-beta.14` 与本地补丁。[Plus Release](https://github.com/lyworks/lilt-plus/releases/tag/lilt-plus-v0.7.2)
- 上游拆分桌面与移动端启动逻辑。Plus 的菜单栏初始化已接入新的桌面启动入口，歌词、扫光、滚动、悬停四键、触控板轻点和原生渲染选项延续。原应用标识、配置、缓存、更新仓库与签名公钥保持兼容。

## 验证结果

- MyGo vet 通过。macOS 全量回归的 7 项失败均在同机纯上游 `f24d030` 复现，涉及背景淡入像素断言、搜索右键撤销和播放页的未跟踪信号读取。排除这 7 项后，其余回归通过。
- 关闭 Go 模块下载并使用空模块缓存完成 Apple Silicon Mac 与 Windows x64 打包。两端安装器、更新整包与 0.7.1 增量包已发布，签名、检查清单和 GitHub 资产校验一致。[发布任务](https://github.com/lyworks/lilt-plus/actions/runs/50589579340)
- 隔离的正式 Mac 0.7.1 应用副本经公开 GitHub 更新源找到、下载并验签 0.7.2 增量包，退出后成功替换。Windows x64 实机更新仍待验证。
