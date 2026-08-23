# catenary-sag

catenary-sag 是柔索悬链线弧垂核算工具。用户给出档距、两端高差、单位长度重量与水平张力 H，工具输出弧垂（相对两支座连线的最大垂直落差）、索长与最低点位置。核心模型是双曲悬链线 y(x) = (H/w)·cosh(wx/H) + C，所有结果都来自闭式解，不使用抛物公式冒充悬链线；抛物线近似 wℓ²/(8H) 只在弧垂/档距很小时才可用，大垂度算例下工具会明确提示其不可用。

能力边界：只核算单跨柔索几何（弧垂、索长、最低点、支点倾角与张力），不做线路派工、路径规划，也不涉及杆端弯矩或 EI 刚度。除正问题外，还提供两个反解：按目标索长反解水平张力（二分迭代，可设迭代上限），以及按目标弧垂/档距比反解张力；温度伸长以薄层模型计入（L' = L(1+α·Δt)）。

## 用法

一条可复现命令（等高档预置算例）：

```text
go run . sag example/level-span.json
```

输出示例：

```text
span=300 m, height_diff=0 m, weight=50 N/m, tension H=50000 N
catenary parameter c=H/w = 1000 m
sag = 11.2711 m (max drop below chord, at x=150 m)
lowest point x = 150 m, y = -11.2711 m
cable length L = 301.126 m (hyperbolic); chord = 300 m
sag/span = 0.03757 -> small-sag
parabolic approx: sag 11.25 m (rel err -0.001873), length 301.125 m (rel err -4.205e-06)
```

其它子命令：

```text
catenary-sag profile <算例.json> [--points N]       沿档距输出 y(x) 采样
catenary-sag tension <算例.json> [--length L] ...   按目标索长反解水平张力
catenary-sag ratio <算例.json> --ratio 0.04         按目标弧垂比反解张力
catenary-sag table <算例.json> --hmin H --hmax H    张力-弧垂扫描表
catenary-sag check <算例.json>                      交叉规则自查
catenary-sag -http :8080                            启动 Web 求解器控制台
catenary-sag version / help
```

### 算例格式

`example/level-span.json` 是等高档预置算例（span 300 m，H 50 kN，w 50 N/m），可直接运行：

```json
{
  "name": "level-span",
  "span": 300,
  "tension": 50000,
  "weight": 50,
  "height_diff": 0
}
```

- `span`：档距（m），必须为正。
- `height_diff`：右支座相对左支座的高度（m），可省略，默认 0。
- `tension`：水平张力 H（N），必须为正。
- `weight`：单位长度重量 w（N/m），必须为正。
- `target_length`：可选，`tension` 子命令反解时使用（也可用 `--length` 覆盖）。

档距、张力、单位重量必须为正；H=0、档距为负、单位重量为 0 等非法输入一律报错并以非零退出码结束，绝不静默给出数值。

## 关键约定

- 悬链线参数 c = H/w；等高档下跨中弧垂等于 c(cosh(ℓ/(2c))−1)，索长等于 2c·sinh(ℓ/(2c))。
- 两端不等高时最低点向低端偏移；高差越大偏移越大。两端等高时最低点恰在跨中。
- 只把 H 加倍，小垂度弧垂约减半；只把档距加倍（H、w 不变），弧垂约变 4 倍（抛物极限）。
- 大垂度（弧垂/档距 > 0.1）时抛物线近似 wℓ²/(8H) 不再可用，报告与 API 都会给出 `regime` 与 `warning`。
- 反解张力按目标索长二分迭代，默认上限 200 次、相对容差 1e-9；目标索长不超过弦长或迭代超限时明确报错。

## Web 求解器

```text
go run . -http :8080
```

打开 http://localhost:8080 ：可加载 `example/level-span.json`，点击“计算弧垂”列出弧垂/索长/最低点，点击“绘制曲线”用 `/api/profile` 返回的采样点绘制悬链线（曲线不是前端写死的抛物或假数据）。非法参数或反解不收敛时页面显示后端返回的错误体。

接口：

- `POST /api/sag`：档距+H+w+高差 → 弧垂、索长、最低点
- `POST /api/profile`：同上 → 沿档距 y(x) 采样点
- `POST /api/tension`：目标索长 → 反解张力（不收敛返回 422 错误 JSON）
- `POST /api/table`：张力区间 → 扫描表
- `POST /api/check`：交叉规则自查
- `GET /api/example`：返回预置算例

## 构建与测试

```text
go build ./...
go test ./...
go run . sag example/level-span.json
```

## 目录

- `internal/geom/` — 悬链线几何内核：参数校验、弧垂、索长、最低点、剖面、抛物对照、交叉规则
- `internal/tension/` — 按索长/弧垂比反解张力的二分求解器与温度伸长
- `internal/webapi/` — HTTP 接口与静态前端服务
- `example/` — 离线小算例
- `web/` — 求解器控制台页面（由 Go 同进程提供）
