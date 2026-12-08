# Lilt Plus 项目状态

更新时间：2026-12-09（0.6.2 发布前源码差异审查完成；待提交与云端验证）

## 当前基准

- 仓库：https://github.com/lyworks/lilt-plus；默认开发分支 `plus`；维护者 Ly。
- 上游：https://github.com/Amamiya23/Lilt（原 mygo-qyin 已迁移）。
- 截至本次核查，远程 `plus` 为 `e04111519804e65df44b68af048a5d491c765c56`，配置版本 0.6.1；最新已发布版本 `lilt-plus-v0.6.1-pre.1`，为预发行版，仅含 macOS ARM64 DMG。
- 本地 0.6.2 在 `sync/upstream-v0.6.1` 集成分支开发，基于上游 v0.6.1 `7c171732ec02e8c61d23e5105bd990157c52ec5e`。合并提交尚未生成；审查报告确认 HEAD 为 `d09f6c7`、MERGE_HEAD 为上述上游提交；实际合并提交以包含本文件的提交为准。不得把远程旧提交视作 0.6.2 的源码。
- 主要开发设备：MacBook Pro M4，Apple Silicon；本地 Go 1.27.4（go.mod 声明 1.27.3）；MyGo v1.0.0-beta.2；主要目标 macOS ARM64、Windows x64。
- 许可证：AGPL-3.0；保留原项目许可证及必要版权声明。

## 已实现与技术决策

- 保持 Go + MyGo 原生桌面架构，使用上游的音频、缓存与网络实现，不另建播放器。
- Plus 独有功能：macOS 菜单栏实时歌词、扫光、平滑滚动、悬停四个播放控制按钮（上一首、播放/暂停、下一首、喜欢）、原生图层渲染及兼容回退、触控板轻点交互修复。上游合并后用户反馈运行正常。
- 独立身份：Lilt Plus、`local.liltplus.player`、`lilt-plus`、`build/plus`；保留独立设置和缓存路径；关于窗口及设置中的维护者显示 Ly；项目主页与反馈指向 Plus 仓库。
- 集成上游 v0.6.1 的 MyGo beta.2、播放页及缓存等变化；解决 app、cache_directory、ui_settings、mygo.json 四处冲突；适配设置导航测试的 Scroll API。
- OTA：配置 `updates.github = lyworks/lilt-plus`、`updates.tagPrefix = lilt-plus-v` 与独立 Ed25519 公钥；恢复框架更新检查、自动检查、下载、安装、重启及失败重试流程；保留应用身份。配置已写入本地，完整 OTA 尚未验收。
- 发布流程：预定 `lilt-plus-v0.6.2` 触发 Actions；核对版本和应用身份；构建 macOS ARM64 与 Windows x64，Windows 生成 NSIS 安装包；串行上传更新清单、签名及构建产物至草稿 Release，验收后人工发布。GitHub 存储库机密 `MYGO_UPDATER_PRIVATE_KEY` 已由维护者添加，实际签名待验证；私钥不得写入仓库、日志或聊天。
- 修复 `TestLoadSkippingPausedAndErrorClassification` 中音频与歌词异步任务的测试收尾竞争，仅修改测试同步，不修改播放器生产代码。

## 发布前源码差异审查

- 本地审查报告 `Lilt-Plus-v062-review.txt`：相对于上游合并基准有 31 个差异文件（修订 README / 新增本文件前），3078 行新增、35 行删除；两次 diff --check 无输出。
- 菜单栏刷新及退出清理、四键控制、原生动画与回退、独立缓存命名空间、原版数据迁移保护均保留。上游缓存迁移通过 newSongCache 获取目标路径。
- updates.go 与上游基准一致；更新仓库、公钥、Tag 前缀由 mygo.json 配置。release.yml 使用独立 Tag、仓库限制、签名机密检查及双平台草稿发布。未发现 vendor 相对于上游的额外改动；许可证与第三方声明未修改。
- 本轮同步 README 的上游地址、版本和 OTA 状态，不改变已验收的程序逻辑。应用内显示 Ly；打包元数据 publisher 保留 lyworks。
- 审查范围为本地导出差异及相关上游实现，并非全量依赖安全审计；实际云端签名和更新安装仍待验证。

## 验收证据

| 项目 | 结果 |
| --- | --- |
| 播放器专项重复测试 | `-count=30` 通过（0.715s） |
| 全量内部测试 | app、lyrics、network、player、qqmusic、speech 均通过；testutil 无测试 |
| macOS ARM64 本地构建 | 0.6.2 成功；APP 19.9 MB、DMG 6.7 MB、7.1s |
| macOS 真机 | 用户反馈正常；关于/设置及主要交互完成本轮人工验收，未替代 OTA 验收 |
| Windows x64 本地交叉编译 | 0.6.2 成功；EXE 21.2 MB，最近一次构建 1.7s；无 NSIS，未生成安装包 |
| Windows 真机 | 待验证 |
| 云端构建、更新签名、正式发布 | 待验证；本次本地构建未签名 OTA 更新包 |
| 实际 OTA | 检查、下载、签名验证、安装、重启与数据保留的完整流程待验证 |

测试与构建数据来源为本地终端输出和维护者反馈；尚无本次 0.6.2 的 GitHub Actions 结果。

## 性能记录与已知问题

- 2026-12-09，上游合并后、OTA 接入前的本地构建（当时应用版本显示 0.6.1）：`top` 61 次采样，剔除首样本，CPU 平均 4.53%（3.6–6.2%），MEM 平均 249.1 MB（247–252 MB）。历史 Plus 后台样本 CPU 4.43%、MEM 141.1 MB；负载条件未严格匹配，不能据此断言性能退化或内存泄漏。
- `vmmap -summary` 记录 physical footprint 221.2 MB、峰值 373.5 MB；诊断期间用户观察到短暂音频卡顿，恢复后正常。不重复运行高负载诊断干扰播放。
- 内存增量暂列后续观察项，不在发布前进行无明确收益的性能重构。
- 本地 macOS 为 MyGo 默认应用签名；并非 Developer ID 公证。应用签名与 OTA 更新包 Ed25519 签名是不同机制。

## 下一步

1. 提交前再次检查工作树与审查报告一致、无未解决冲突、无意外文件或签名私钥；同步 README 和本状态文档。
2. 将本文件随已审查的合并结果提交；更新实际提交信息或注明以包含本文件的提交为准。安全快进 `plus` 并推送。
3. 核对远程版本、Tag、Actions 可用性及签名配置；经维护者确认后创建并推送 `lilt-plus-v0.6.2`，检查草稿 Release 中两平台的安装产物、更新清单、签名和校验值，再发布。
4. 0.6.2 是首个计划支持独立 OTA 的版本；旧预发行客户端未启用此机制，需先手动安装可信新版本。保留稳定旧应用及用户数据。用受控旧版本客户端或下一正式版本验证实际 OTA，不能将 0.6.2 检查到自身为最新视作升级成功。
5. Windows 真机验证；记录真实发布与 OTA 结果，持续维护本文件及 CHANGELOG.md。

## 新会话恢复

优先读取本文件、CHANGELOG.md、mygo.json、go.mod、docs/、.github/workflows/、最新源码及提交、Release 和 Actions 结果。若仍在本地开发，先检查分支和未提交修改。实际源码及测试证据优先于历史聊天；不凭记忆推断已发布或已验收状态。
