// Command gen_ole 生成 OLE 嵌入验证样本。
//
// 用法（仓库根）：
//
//	go run ./scripts/gen_ole -data <ole-file> -progid Excel.Sheet.8 -out .l3-output/links/ole.pptx
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/F31/go-pptx/v2/pptx"
)

func main() {
	dataPath := flag.String("data", "", "OLE compound file to embed")
	progID := flag.String("progid", "Package", "OLE ProgID")
	link := flag.String("link", "", "linked OLE target (instead of -data)")
	icon := flag.Bool("icon", false, "show OLE object as icon")
	manual := flag.Bool("manual", false, "disable automatic link update")
	out := flag.String("out", ".l3-output/links/ole.pptx", "output pptx")
	flag.Parse()
	if *dataPath == "" && *link == "" {
		fmt.Fprintln(os.Stderr, "gen_ole: -data or -link is required")
		os.Exit(2)
	}
	var data []byte
	if *dataPath != "" {
		var err error
		data, err = os.ReadFile(*dataPath)
		if err != nil {
			panic(err)
		}
	}
	p, err := pptx.New()
	if err != nil {
		panic(err)
	}
	defer p.Close()
	layouts, _ := p.Layouts()
	s, _ := p.AddSlide(layouts[0])
	if _, err := s.AddOLEObject(context.Background(), pptx.OLEObjectSpec{
		Data: data, LinkTarget: *link, ProgID: *progID, Name: "Object",
		X: 1000000, Y: 1000000, Width: 3000000, Height: 2000000,
		ShowAsIcon: *icon, LinkManualUpdate: *manual,
	}); err != nil {
		panic(err)
	}
	if _, err := p.Save(context.Background(), *out, pptx.WithSaveOverwrite(true)); err != nil {
		panic(err)
	}
	fmt.Println("wrote", *out)
}
