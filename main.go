// Command ect-lift 是涡流探头提离阻抗核算命令行工具。
//
// 用户以 JSON 给出线圈频率、电导率、磁导率、提离与等效线圈参数
// （空芯电感、耦合系数），工具在归一化阻抗平面上给出 ReZ、ImZ 与
// 趋肤深度 δ=√(2/ωμσ)，并分离提离轨迹与缺陷轨迹方向。
//
// 子命令：
//
//	ect-lift plane <算例.json>     打印 ReZ、ImZ、δ、是否偏提离线
//	ect-lift scan <算例.json>      提离扫描，检查点沿平滑弧移向空芯
//	ect-lift defect <算例.json>    缺陷位移方向与提离方向及夹角
//	ect-lift check <算例.json>     交叉规则自查（f×2⇒δ/√2、σ→0 空芯、夹角）
//	ect-lift version               打印版本
//	ect-lift help                  显示帮助
//
// 算例文件路径可写 "-" 表示从 stdin 读取。
//
// 所有错误写入 stderr 并以非零退出码结束；非法输入绝不静默给出数值。
package main

import (
	"fmt"
	"os"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
	"ect-lift/internal/plane"
)

// version 是 CLI 版本号。
const version = "1.0.0"

// usageText 是帮助文本。
const usageText = `ect-lift —— 涡流探头提离阻抗核算

用法:
  ect-lift plane <算例.json>     打印 ReZ、ImZ、趋肤深度 δ、是否偏提离线
  ect-lift scan <算例.json>      提离扫描：从 0 到当前提离 +3 倍特征长度
  ect-lift defect <算例.json>    打印缺陷位移方向、提离线方向与夹角
  ect-lift check <算例.json>     交叉规则自查（f×2⇒δ/√2、提离走向空芯、σ→0、夹角）
  ect-lift version               打印版本
  ect-lift help                  显示本帮助

算例示例:
  ect-lift plane example/al-plate.json

算例文件可写 "-" 从 stdin 读取:
  cat example/al-plate.json | ect-lift plane -

输入 JSON 字段:
  顶层: name（可选）、coil、material、defect（可选）
  coil: frequency_hz、lift_off_mm、radius_mm、turns（可选）、l0_h、
        k0、coupling_char_mm
  material: conductivity_sm、relative_permeability（默认 1）、thickness_mm
  defect: slot_depth_mm（默认 0）

失败行为:
  频率≤0、提离<0、电导率<0、线圈半径≤0、L0≤0、k0 不在 (0,1)、
  磁导率≤0、板厚≤0、槽深<0、JSON 非法、文件不存在——一律向 stderr
  输出错误信息并以非零退出码结束。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 ect-lift help 查看用法")
	}
	switch args[0] {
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

// runPlane 打印归一化阻抗平面上的单点与偏离判定。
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

// runScan 打印提离扫描序列。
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

// runDefect 打印缺陷位移方向与提离方向的夹角。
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

// runCheck 执行交叉规则自查。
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

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "ect-lift: "+format+"\n", a...)
	os.Exit(1)
}
