# Client Compatibility Matrix v2.4 (Links, Geometry, Groups, Connectors, Picture Clip & Charts)

Date: 2026-12-04

Sample: `scripts/gen_links` → `01-links-custom.pptx`
- external URL on AutoShape (`https://example.com`)
- internal slide jump on TextRun
- `a:custGeom` path (moveTo/lnTo/arcTo/cubicBezTo/quadBezTo/close) + `gdLst` guide
- `p:grpSp` from two AutoShapes
- `p:cxnSp` straight connector with arrow + `stCxn`/`endCxn`
- `p:pic/a:custGeom` triangle crop + `alphaModFix` 35%
- page-coordinate freeform triangle
- smoothed closed freeform (Catmull-Rom, Tension=0.65, RDP simplification)
- `c:doughnutChart` with holeSize
- `c:areaChart` and `c:radarChart` with axes
- `c:bar3DChart` + `c:view3D`
- `c:scatterChart` with xVal/yVal + two valAx
- `c:bubbleChart` with bubbleSize + two valAx
- `c:barChart` + `c:lineChart` combo sharing axes
- combo with secondary axis (2 catAx + 2 valAx)
- `c:barChart` + `c:lineChart` + `c:areaChart` combo
- stacked bar (`grouping=stacked`)
- area overlay with secondary axis
- legend at bottom + hidden entry + font size/overlay + Arial font
- chart title Combo (red bold)
- axis titles rich Q/uarter (blue bold + underline/theme color) + Revenue + value title -90°
- legend manual layout x=0.65/w=0.3
- note: PowerPoint drops legend spPr/txPr when manualLayout is present; styles are verified on chart6 without layout
- secondary axis titles Amount/Rate + Right Cat + 12/9pt Courier/Verdana
- least-squares freeform on slide 1
- table with built-in style ID + both diagonal borders
- site-anchored connector (rect top -> rect left)
- outer shadow on linked roundRect
- glow on picture, soft edge on text box, reflection on custGeom
- inner shadow on first connector shape, fill overlay on second
- note: PowerPoint may drop glow when combined with outerShdw in one effectLst
- blur on grouped child shape
- area+line combo chart on slide 3
- bar/line/area/secondary-bar series-level labels on combo slides
- series solid fill/line colors on combo slide
- line/scatter series markers on combo and scatter slides
- value/category major gridlines on combo slide
- value/category number formats on combo slide
- note: fillOverlay color must be wrapped in solidFill or PowerPoint rejects the file
- note: PowerPoint/WPS keep a:blur@rad but drop grow="1" on resave
- guide formula eval (unit/golden check)
- line+line secondary series Left/Right
- bar+bar secondary series Left/Right
- auto-routed connector between group/custom shape
- SetShapePosition moves custom shape and reroutes connector
- bubble legend yellow fill + 1pt red border + 12pt Arial

| Client | Version | Open | Save/Resave | Notes |
|---|---|---|---|---|
| LibreOffice | 24.2.7.2 | ok | PDF export ok | Headless `impress_pdf_Export`；未做像素级检查 |
| PowerPoint | 16.0 | ok | ok | COM Open/SaveAs 24；截图 11 页；3D 保留 |
| WPS | 12.0 | ok | ok | COM Open/SaveAs 24；截图 11 页；3D 降级为二维 barChart |

Evidence: `.l3-output/links/01-links-custom.{pptx,pdf,ppt-resaved.pptx,wpp-resaved.pptx}` + `screenshots/{ppt,wpp}/` (gitignored).

## OLE sample

`scripts/gen_ole` 嵌入/链接有效 `.xls`：PowerPoint 16 与 WPS 12 `OPEN=ok SAVE=ok`；LibreOffice PDF ok。

- 嵌入对象 `showAsIcon="1"` 重存保留。
- 链接对象 `updateAutomatic="0"` 重存可被客户端省略（默认 false），语义仍为手动更新。

Known limits: 未验证点击行为；只验证文件可打开/可导出。自动路由/freeform、alpha mask 几何、公式求值、其他组合/多线多轴不在本批次。
