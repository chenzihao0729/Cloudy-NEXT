# Cloudy-NEXT

<img src="resources/amicon.png" width="120" alt="Cloudy-NEXT 图标">

Zihao C 维护的音乐桌面客户端，基于 [nya-owo/cloudy](https://github.com/nya-owo/cloudy) 修改。用 Go 和 [MyGo](https://github.com/egoist/mygo) 编写，原生界面，不用 WebView，占用小、启动快。

## 基于原项目增加的功能

- **多平台搜索**：搜索结果可同时展示网易云音乐、QQ 音乐、酷狗音乐、酷我音乐和咪咕音乐的歌曲，优先展示网易云音乐结果。
- **指定平台搜索**：点击搜索框左侧的平台图标，可以切换为聚合搜索或单独搜索指定平台。
- **音源标识**：聚合搜索结果会在歌手名称旁显示 `wy`、`tx`、`kg`、`kw`、`mg` 等来源标签；指定平台搜索时不重复显示标签。
- **播放源插件**：可以在设置中添加兼容的付费音源 `.js` 插件，并在启用前检查插件是否有效。
- **多平台歌曲信息**：QQ 音乐、酷狗音乐、酷我音乐和咪咕音乐的搜索结果支持读取对应平台的歌曲、歌手、专辑、封面和时长等信息。
- **统一搜索体验**：来自不同平台的相同歌曲会合并展示，减少重复结果；搜索排序会综合歌曲名称、歌手、专辑和版本信息。

## 下载

到 [Releases](https://github.com/chenzihao0729/Cloudy-NEXT/releases) 下载安装包。目前只提供 Windows 版本。安装包没有代码签名，Windows 可能提示“已保护你的电脑”，点“更多信息”后选“仍要运行”。

## 构建

需要 Go 1.27+。

```bash
go tool mygo dev     # 开发模式运行
go tool mygo build   # 打包到 build/
go test -timeout 45m ./...  # 运行测试（internal/app 超过默认的 10 分钟）
```

## AI 贡献者

Cloudy-NEXT 由 **Zihao C** 维护，同时借助 AI 工具协助完成开发工作。

| 贡献者 | 所属组织 | 角色 |
|---|---|---|
| **nya-owo** | 独立开发者 | 原项目作者 |
| **OpenAI Codex** | OpenAI | AI 编程助手 |

## 致谢

- [nya-owo/cloudy](https://github.com/nya-owo/cloudy)：原项目，感谢作者 nya-owo
- [timeshiftsauce/CeruMusic](https://github.com/timeshiftsauce/CeruMusic)：自定义音源脚本协议
- [egoist/mygo-cloudmusic](https://github.com/egoist/mygo-cloudmusic)：上游项目参考
- [Lucide](https://lucide.dev)：部分图标（ISC 许可）
- [MyGo](https://github.com/egoist/mygo)：原生 UI 与应用框架
- [NeteaseCloudMusicApi](https://github.com/Binaryify/NeteaseCloudMusicApi)：eapi 加密与登录流程的参考
- [folia-major](https://github.com/chthollyphile/folia-major)：歌词动画效果的参考
- [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx)、[Qwen3-ASR](https://github.com/QwenLM/Qwen3-ASR) 与 [Silero VAD](https://github.com/snakers4/silero-vad)：本机语音识别

本项目与网易云音乐官方无关，音乐版权归各权利人所有。

## 许可证

[AGPL-3.0](LICENSE)
