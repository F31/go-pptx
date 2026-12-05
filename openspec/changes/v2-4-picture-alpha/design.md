## Context

图片像素填充在 `p:pic/p:blipFill/a:blip`；透明度标准写法是 `a:alphaModFix@amt`（0–100000，100000 不透明）。

## Decisions

1. `SetTransparency(percent float64)`：校验有限且 [0,100]；amt=round((100-percent)*1000)。
2. 在 `a:blip` 内替换/插入 `a:alphaModFix`；自闭合 blip 展开。
3. `Transparency()` 读取 amt，返回 (100000-amt)/1000；无元素返回 0。
4. 失败零残留；不新增图片字段，保持 AddPicture 签名不变。
5. 不做 alpha mask 几何/图层/效果全集。

## Non-goals

alpha mask 几何、图层蒙版、Blip 效果全集、OLE/SmartArt。
