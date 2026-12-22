# Vantaloom-releases

Vantaloom 桌面版的下载仓。安装包和组件在 [Releases](https://github.com/Vantaloom/Vantaloom-releases/releases)，摘要见各版本的 `SHA256SUMS`。

Release 公开后，`.github/workflows/npm.yml` 会把六个首装包重新打包成 `@vantaloom/seed-*` 并发布到 npm。打包结果必须和 Release 登记的 `.tgz.sha256` 一致，否则停止。失败后可在 Actions 里重跑，已发布的包会跳过。
