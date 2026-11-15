# 最小 Spine 渲染示例

源数据只有一根骨骼、一张程序化纹理和一段旋转动画。示例也在通用原生发布包内。解压后在包的根目录运行。

```sh
./spine-worker -config examples/minimal/session.json -output minimal.mp4
```

Windows 使用 `spine-worker.exe`。程序用相同目录下的原生库和着色器。输出为 160×160、30 FPS、2 秒的 H.264 视频。运行环境需要 FFmpeg、FFprobe 和图形驱动。纯 CPU 的 Linux 可使用 Mesa 软件 Vulkan。
