# ect-lift

ect-lift 是 Go 实现的涡流探头提离阻抗核算工具，提供 **CLI 子命令**与 **HTTP JSON API**。它读入线圈频率、电导率、磁导率、提离高度与等效线圈参数（空芯电感、耦合系数），用变压器等效电路折算探头的输入阻抗，在归一化阻抗平面上给出 ReZ、ImZ 与趋肤深度 δ=√(2/ωμσ)，并分离「提离轨迹」与「缺陷轨迹」两个方向的信号变化。输入来自 JSON 算例文件（也可用 `-` 读 stdin），输出打印到 stdout；频率非正、提离为负、电导率为负、线圈半径为 0 等非法输入一律写入 stderr 并以非零退出码结束，绝不静默给出数值。它只做阻抗核算，不含探伤工单、委托单等业务功能。

## HTTP 服务

```bash
go run . serve -addr :8080
curl -sS http://127.0.0.1:8080/health
curl -sS -X POST http://127.0.0.1:8080/api/plane \
  -H 'Content-Type: application/json' \
  -d @example/al-plate.json
```

| 路由 | 方法 | 说明 |
|------|------|------|
| `/health` | GET | 健康检查 |
| `/api/plane` | POST | 单点 ReZ/ImZ、趋肤深度、偏离提离线判定 |
| `/api/scan` | POST | 提离扫描轨迹 |
| `/api/defect` | POST | 缺陷位移方向与提离方向夹角 |
| `/api/check` | POST | 交叉规则自查 |

请求体为算例 JSON（字段同下节）。

## CLI 用法

一条可复现命令：

```bash
go run . plane example/al-plate.json
```

输出该算例的 ReZ、ImZ、趋肤深度 δ（mm）、空芯参考点，以及当前点是否偏离提离线：

```
== ect-lift: al-plate-1mhz-lift1mm ==
频率            : 1.000000 MHz
电导率           : 3.500e+07 S/m
磁导率 μr        : 1
提离            : 1 mm
趋肤深度 δ        : 0.0851 mm
空芯参考          : Re=1 Im=0
ReZ           : 1.043341
ImZ           : 0.008644
偏提离线          : true（角度 89.3°，偏移 0.0023）
```

本例带 0.8 mm 槽深，信号偏离提离线；把算例的 `slot_depth_mm` 改为 0 后 `偏提离线` 会显示 false。

其他子命令：

```bash
go run . scan example/al-plate.json
go run . defect example/al-plate.json
go run . check example/al-plate.json
go run . version
go run . help
```

算例文件路径写 `-` 表示从 stdin 读取：`cat example/al-plate.json | go run . plane -`。

## 输入 JSON

顶层字段：`name`、`coil`、`material`、`defect`。

- `coil`：`frequency_hz`（Hz）、`lift_off_mm`（mm）、`radius_mm`（mm）、`turns`（整数匝数）、`l0_h`（空芯电感 H）、`k0`（耦合系数，0<k0<1）、`coupling_char_mm`（提离耦合特征长度 mm）
- `material`：`conductivity_sm`（S/m）、`relative_permeability`（默认 1）、`thickness_mm`（板厚 mm）
- `defect`：`slot_depth_mm`（槽深 mm，默认 0）

校验规则：`frequency_hz>0`、`lift_off_mm≥0`、`radius_mm>0`、`conductivity_sm>0`、`relative_permeability>0`、`l0_h>0`、`k0>0`、`thickness_mm>0`、`slot_depth_mm≥0`、`coupling_char_mm>0`，违反即报错。

## 关键约定

- 归一化阻抗以空芯为参考：`z=Z/(jωL₀)`，空芯点恒为 (1, 0)。电导率趋于 0 时点回到空芯。
- 提离只改耦合 k；缺陷（槽深）只改次级环等效电阻，两个方向在阻抗平面上有确定夹角。
- 双频混合可把工作提离处的提离梯度压到接近零，槽深位移仍留在混合通道里。
- 趋肤深度 `δ=√(2/(ωμ₀μr·σ))`：频率加倍时 δ 变为 1/√2。
- 所有错误写 stderr、退出码非零；成功路径退出码为 0。

## 构建与测试

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
go vet ./...
```

只依赖 Go 标准库。
