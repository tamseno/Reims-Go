# Reims-Go · Tamseno

**Windows x64 · Alpha**　[下载发行版](https://github.com/tamseno/Reims-Go/releases) · [客户端源码](https://github.com/tamseno/Reims-Go) · [运行时源码](https://github.com/tamseno/reims-vgpu)

这是基于 [Nwflower/Reims-Go](https://github.com/Nwflower/Reims-Go) 的社区分支。Windows 版配套独立构建的 reims-vgpu、metal2vulkan、QEMU/WHPX 和 reims-util。此包没有 macOS 安装器、虚拟硬盘或 Apple 账户信息。

## 首次使用

1. 在桌面客户端发布页下载以 `-windows-amd64-full.zip` 结尾的文件。对照同页 `SHA256SUMS.txt`，用 PowerShell 的 `Get-FileHash` 校验 ZIP。解压到单独目录，保留 EXE 旁的 `.tar.zst` 文件。
2. 打开 EXE，选择全新的数据目录。完整版将校验随附运行时的 SHA-256、平台、版本和逐文件摘要并激活。仅下载 EXE 时可在向导中在线安装。离线安装仅涵盖客户端与运行时。安装客体需另备 macOS 安装资源。
3. 使用已启用 WHPX 的 Windows 和支持 Vulkan 的显卡。确认运行时页已激活 Tamseno 的 x86-64 版本，然后创建虚拟机。请勿让两个管理器同时管理同一份数据或磁盘。
4. 使用 reims-vgpu 图形设备。需要高刷时，在虚拟机设置的显示页打开「高刷新率模式」，关机后重新启动。保留自动刷新率可跟随屏幕。切回时关闭该项并重新启动。

## 性能与兼容性

- 高刷模式只对声明 `windows-dcomp-high-refresh` 能力的运行时生效，使用 DirectComposition，窗口模式下保持客体分辨率。手动指定的显示路径优先。预设默认关闭，不强制指定刷新率、内存或 CPU 数量。
- 新配置不自动绑核，不提升 QEMU 进程优先级，不自动启用 ASLR 规则。客户端也不默认覆盖进程 EcoQoS。原运行时内部的线程提示保留。
- Windows 使用独立的窗口实例、托盘和 `%APPDATA%\reims-go-tamseno\location.json`。推荐目录为各磁盘下的 `Data\reims-go-tamseno`。显式设置的 `REIMS_GO_DATA_ROOT`、`REIMS_GO_LOCATION_FILE` 或命令行数据目录会覆盖默认位置。切勿指定另一个客户端正在使用的目录。
- 该运行时没有声明社区分支专属的挂起恢复、原始物理盘或兼容图形包能力。请先在独立 VM 验证所需功能。刷新率为屏幕和应用允许的目标，重动画及冷启动的满帧表现仍待实测。

## 更新与回退

Windows x64 新配置默认使用本仓库的 Alpha 渠道。客户端在「关于」检查更新，运行时在「运行时」页刷新、选择版本并激活。两个版本独立。已有配置保留原频道与运行时。关闭 Alpha 后可能暂时看不到可用版本。切换前正常关闭虚拟机，保留旧运行时和数据备份。首次安装之外，解压新包不会替换已激活的运行时。

独立 EXE 的更新依赖 GitHub 发布资产的 SHA-256。运行时使用 `runtime-<版本>` 发布页上的校验清单与对应源包。下载源限于发行版默认渠道，显式配置的开发者源除外。摘要校验不能替代发布者签名。本版未附 Windows 代码签名。

## 维护者构建

使用 Go 1.27.5、Node.js 22 或更高版本、pnpm 10、Wails CLI 2.17.1 和 PowerShell 7。前端依赖安装后按序执行以下命令。运行时目录须含经过核验的归档和校验清单。构建脚本将随包运行时的版本与摘要写入 EXE，输出在仓库的 `.debug/runs/tamseno/<标签>`。

```powershell
pnpm --dir frontend install --frozen-lockfile
node scripts/test.mjs release
./scripts/build-tamseno.ps1 -Tag v0.3.2-alpha.1001 -Runtime 26b642f12 -RuntimeDir .debug/runs/tamseno/runtime-stage
```

客户端使用 Apache-2.0。运行时在独立进程中运行，许可和构建来源见其 `NOTICE.md`、`licenses/`、`manifest.json` 以及对应发布页的源包。
