package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
	"ect-lift/internal/plane"
	"ect-lift/internal/server"
)

const version = "1.0.0"

const usageText = `ect-lift —— 涡流探头提离阻抗核算

用法:
  ect-lift serve [-addr :8080]     启动 HTTP 服务（/health、/api/plane 等）
  ect-lift plane <算例.json>       打印 ReZ、ImZ、趋肤深度 δ、是否偏提离线
  ect-lift scan <算例.json>        提离扫描：从 0 到当前提离 +3 倍特征长度
  ect-lift defect <算例.json>      打印缺陷位移方向、提离线方向与夹角
  ect-lift check <算例.json>       交叉规则自查（f×2⇒δ/√2、提离走向空芯、σ→0、夹角）
  ect-lift version                 打印版本
  ect-lift help                    显示本帮助

算例示例:
  ect-lift plane example/al-plate.json

算例文件可写 "-" 从 stdin 读取:
  cat example/al-plate.json | ect-lift plane -

HTTP API:
  POST /api/plane   单点阻抗与偏离判定
  POST /api/scan    提离扫描轨迹
  POST /api/defect  缺陷方向与夹角
  POST /api/check   交叉规则自查
  GET  /health      健康检查
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 ect-lift help 查看用法")
	}
	switch args[0] {
	case "serve":
		runServe(args[1:])
	case "plane":
		if len(args) < 2 {
			fail("plane 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runPlane(args[1])
	case "scan":
		if len(args) < 2 {
			fail("scan 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runScan(args[1])
	case "defect":
		if len(args) < 2 {
			fail("defect 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runDefect(args[1])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCheck(args[1])
	case "version", "-v", "--version":
		fmt.Printf("ect-lift %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 ect-lift help 查看用法", args[0])
	}
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "listen address")
	fs.Parse(args)
	log.Printf("ect-lift listening on %s", server.FormatAddr(*addr))
	if err := server.ListenAndServe(server.Config{Addr: *addr}); err != nil {
		log.Fatal(err)
	}
}

func runPlane(path string) {
	c, err := config.LoadCase(path)
	if err != nil {
		fail("%v", err)
	}
	m, err := core.Build(c)
	if err != nil {
		fail("%v", err)
	}
	text, err := plane.PlaneReport(m)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(text)
}

func runScan(path string) {
	c, err := config.LoadCase(path)
	if err != nil {
		fail("%v", err)
	}
	m, err := core.Build(c)
	if err != nil {
		fail("%v", err)
	}
	text, err := plane.ScanReport(m)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(text)
}

func runDefect(path string) {
	c, err := config.LoadCase(path)
	if err != nil {
		fail("%v", err)
	}
	m, err := core.Build(c)
	if err != nil {
		fail("%v", err)
	}
	text, err := plane.DefectReport(m)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(text)
}

func runCheck(path string) {
	c, err := config.LoadCase(path)
	if err != nil {
		fail("%v", err)
	}
	text, err := plane.CrossCheckReport(c)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(text)
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "ect-lift: "+format+"\n", a...)
	os.Exit(1)
}
