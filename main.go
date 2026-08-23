// Command catenary-sag 是柔索悬链线弧垂核算工具：给定档距、两端高差、
// 单位长度重量与水平张力，输出弧垂、索长与最低点位置，并可通过
// `-http :8080` 启动带交互页面的求解器控制台。
//
// 子命令：
//
//	catenary-sag sag <算例.json>             计算弧垂/索长/最低点
//	catenary-sag profile <算例.json> [--points N]  输出沿档 y(x) 采样
//	catenary-sag tension <算例.json> [选项]   按目标索长反解水平张力
//	catenary-sag check <算例.json>           交叉规则自查
//	catenary-sag version / help
//	catenary-sag -http :8080                 启动 Web 求解器
//
// 非法输入一律向 stderr 输出错误并以非零退出码结束。
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"time"

	"catenary-sag/internal/geom"
	"catenary-sag/internal/tension"
	"catenary-sag/internal/webapi"
)

// version 是工具版本号。
const version = "1.0.0"

// webFS 与 exampleFS 把前端与预置算例打进二进制，避免运行时依赖 cwd。
//
//go:embed web
var webFS embed.FS

//go:embed example
var exampleFS embed.FS

// usageText 是帮助文本。
const usageText = `catenary-sag —— 柔索悬链线弧垂核算

用法:
  catenary-sag sag <算例.json>                    计算弧垂、索长、最低点
  catenary-sag profile <算例.json> [--points N]   沿档距输出 y(x) 采样点
  catenary-sag tension <算例.json> [选项]         按目标索长反解水平张力
  catenary-sag ratio <算例.json> --ratio <r>      按目标弧垂/档距比反解张力
  catenary-sag table <算例.json> --hmin <H> --hmax <H> [--steps N]
                                                  张力扫描表（H 加大弧垂减小）
  catenary-sag check <算例.json>                  交叉规则自查
  catenary-sag -http :8080                        启动 Web 求解器控制台
  catenary-sag version / help

tension 选项:
  --length <m>       目标索长（缺省读算例的 target_length 字段）
  --maxiter <N>      二分最大迭代次数（默认 200）
  --tol <t>          相对容差（默认 1e-9）
  --alpha <a>        线膨胀系数 1/degC（可选，温度伸长）
  --dt <d>           温度变化 degC（可选）

算例示例:
  catenary-sag sag example/level-span.json
  catenary-sag table example/level-span.json --hmin 20000 --hmax 120000 --steps 6

说明:
  算例 JSON 字段：span（档距 m）、height_diff（右端相对左端高差 m，
  可缺省为 0）、tension（水平张力 H，N）、weight（单位长度重量，N/m）。
  档距、张力、单位重量必须为正，否则报错并以非零退出码结束。
  弧垂/索长/最低点全部来自双曲悬链线闭式解；大垂度时抛物线近似
  w*l^2/(8H) 不可用，报告会给出提示。
`

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "-http" || args[0] == "--http") {
		addr := ":8080"
		if len(args) > 1 {
			addr = args[1]
		}
		runServer(addr)
		return
	}
	runCLI(args)
}

// runServer 启动同进程 Web 求解器。
func runServer(addr string) {
	webRoot, err := fs.Sub(webFS, "web")
	if err != nil {
		fail("embedded web assets unavailable: %v", err)
	}
	exampleRoot, err := fs.Sub(exampleFS, "example")
	if err != nil {
		fail("embedded examples unavailable: %v", err)
	}
	srv := webapi.NewServer(webRoot, exampleRoot)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Printf("catenary-sag %s 求解器已启动：http://localhost%s\n", version, addr)
	fmt.Printf("  GET  /             前端页面\n")
	fmt.Printf("  POST /api/sag      弧垂/索长/最低点\n")
	fmt.Printf("  POST /api/profile  沿档距 y(x)\n")
	fmt.Printf("  POST /api/tension  按目标索长反解张力\n")
	fmt.Printf("  POST /api/table    张力-弧垂扫描\n")
	fmt.Printf("  POST /api/check    交叉规则自查\n")
	if err := httpSrv.ListenAndServe(); err != nil {
		fail("http server: %v", err)
	}
}

// runCLI 分发子命令。
func runCLI(args []string) {
	if len(args) == 0 {
		fmt.Print(usageText)
		return
	}
	switch args[0] {
	case "sag":
		runSag(rest(args))
	case "profile":
		runProfile(rest(args))
	case "tension":
		runTension(rest(args))
	case "ratio":
		runRatio(rest(args))
	case "table":
		runTable(rest(args))
	case "check":
		runCheck(rest(args))
	case "version", "-v", "--version":
		fmt.Printf("catenary-sag %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 catenary-sag help 查看用法", args[0])
	}
}

// rest 去掉子命令名后剩余参数。
func rest(args []string) []string {
	return args[1:]
}

// runSag 加载算例并打印弧垂核算报告。
func runSag(args []string) {
	if len(args) < 1 {
		fail("sag 需要一个算例文件参数")
	}
	c, err := geom.LoadCaseFile(args[0])
	if err != nil {
		fail("%v", err)
	}
	cat, err := geom.NewCatenary(c.Params)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(geom.NewSagReport(cat).FormatReport())
}

// runProfile 加载算例并打印沿档距 y(x) 采样。
func runProfile(args []string) {
	if len(args) < 1 {
		fail("profile 需要一个算例文件参数")
	}
	points := geom.DefaultProfilePoints
	restArgs := args[1:]
	for i := 0; i < len(restArgs); i++ {
		if restArgs[i] == "--points" {
			if i+1 >= len(restArgs) {
				fail("--points 缺少数值")
			}
			n, err := strconv.Atoi(restArgs[i+1])
			if err != nil || n < 2 {
				fail("--points 需要 ≥2 的整数，实际 %q", restArgs[i+1])
			}
			points = n
			i++
		} else {
			fail("profile 未知参数 %q", restArgs[i])
		}
	}
	c, err := geom.LoadCaseFile(args[0])
	if err != nil {
		fail("%v", err)
	}
	cat, err := geom.NewCatenary(c.Params)
	if err != nil {
		fail("%v", err)
	}
	prof := cat.BuildProfile(points)
	fmt.Printf("profile: %d points, sag=%.6g m, length=%.6g m\n",
		len(prof.Points), prof.Sag, prof.Length)
	fmt.Print(geom.FormatProfile(&prof))
}

// runTension 按目标索长反解水平张力。
func runTension(args []string) {
	if len(args) < 1 {
		fail("tension 需要一个算例文件参数")
	}
	opt := tension.SolveOptions{}
	var length, alpha, dt float64
	haveLength, haveAlpha, haveDT := false, false, false
	for i := 1; i < len(args); i++ {
		key := args[i]
		if i+1 >= len(args) {
			fail("tension 参数 %s 缺少取值", key)
		}
		val := args[i+1]
		i++
		switch key {
		case "--length":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--length 需要数值，实际 %q", val)
			}
			length, haveLength = v, true
		case "--maxiter":
			v, err := strconv.Atoi(val)
			if err != nil {
				fail("--maxiter 需要整数，实际 %q", val)
			}
			opt.MaxIterations = v
		case "--tol":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--tol 需要数值，实际 %q", val)
			}
			opt.Tolerance = v
		case "--alpha":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--alpha 需要数值，实际 %q", val)
			}
			alpha, haveAlpha = v, true
		case "--dt":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--dt 需要数值，实际 %q", val)
			}
			dt, haveDT = v, true
		default:
			fail("tension 未知参数 %q", key)
		}
	}
	c, err := geom.LoadCaseFile(args[0])
	if err != nil {
		fail("%v", err)
	}
	target := c.TargetLength
	if haveLength {
		target = length
	}
	if target <= 0 {
		fail("tension 需要目标索长：算例 target_length 字段或 --length 参数")
	}
	res, err := tension.SolveTension(c.Span, c.Weight, c.HeightDiff, target, opt)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("算例: %s\n", c.SpanDescribe())
	fmt.Print(res.FormatResult())
	if haveAlpha || haveDT {
		if err := geom.ValidateAlpha(alpha); err != nil {
			fail("%v", err)
		}
		info := tension.ComputeThermal(res.Report.Len, alpha, dt)
		fmt.Print(tension.FormatThermal(info))
	}
}

// runRatio 按目标弧垂比反解水平张力。
func runRatio(args []string) {
	if len(args) < 1 {
		fail("ratio 需要一个算例文件参数")
	}
	opt := tension.SolveOptions{}
	var ratio float64
	haveRatio := false
	for i := 1; i < len(args); i++ {
		key := args[i]
		if i+1 >= len(args) {
			fail("ratio 参数 %s 缺少取值", key)
		}
		val := args[i+1]
		i++
		switch key {
		case "--ratio":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--ratio 需要数值，实际 %q", val)
			}
			ratio, haveRatio = v, true
		case "--maxiter":
			v, err := strconv.Atoi(val)
			if err != nil {
				fail("--maxiter 需要整数，实际 %q", val)
			}
			opt.MaxIterations = v
		case "--tol":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--tol 需要数值，实际 %q", val)
			}
			opt.Tolerance = v
		default:
			fail("ratio 未知参数 %q", key)
		}
	}
	if !haveRatio {
		fail("ratio 需要 --ratio 参数（目标弧垂/档距）")
	}
	c, err := geom.LoadCaseFile(args[0])
	if err != nil {
		fail("%v", err)
	}
	res, err := tension.SolveTensionBySagRatio(c.Span, c.Weight, c.HeightDiff, ratio, opt)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("算例: %s\n", c.SpanDescribe())
	fmt.Printf("目标弧垂/档距 = %.6g\n", ratio)
	fmt.Print(res.FormatResult())
}

// runTable 对一组张力打印弧垂扫描表。
func runTable(args []string) {
	if len(args) < 1 {
		fail("table 需要一个算例文件参数")
	}
	hMin, hMax := 0.0, 0.0
	steps := 11
	restArgs := args[1:]
	for i := 0; i < len(restArgs); i++ {
		key := restArgs[i]
		if i+1 >= len(restArgs) {
			fail("table 参数 %s 缺少取值", key)
		}
		val := restArgs[i+1]
		i++
		switch key {
		case "--hmin":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--hmin 需要数值，实际 %q", val)
			}
			hMin = v
		case "--hmax":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--hmax 需要数值，实际 %q", val)
			}
			hMax = v
		case "--steps":
			v, err := strconv.Atoi(val)
			if err != nil {
				fail("--steps 需要整数，实际 %q", val)
			}
			steps = v
		default:
			fail("table 未知参数 %q", key)
		}
	}
	if hMin <= 0 {
		fail("table 需要 --hmin > 0")
	}
	if hMax <= hMin {
		fail("table 需要 --hmax > --hmin")
	}
	c, err := geom.LoadCaseFile(args[0])
	if err != nil {
		fail("%v", err)
	}
	grid := geom.TensionGrid(hMin, hMax, steps)
	table, err := geom.BuildScenarioTable(c.Span, c.Weight, c.HeightDiff, grid)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(geom.FormatTable(table))
}

// runCheck 对算例执行交叉规则自查。
func runCheck(args []string) {
	if len(args) < 1 {
		fail("check 需要一个算例文件参数")
	}
	c, err := geom.LoadCaseFile(args[0])
	if err != nil {
		fail("%v", err)
	}
	cc, err := geom.CheckCrossRules(c.Params)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== 交叉规则自查：%s ==\n", c.SpanDescribe())
	fmt.Print(cc.CheckSummary())
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "catenary-sag: "+format+"\n", a...)
	os.Exit(1)
}
