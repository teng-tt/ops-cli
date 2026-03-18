# OPS-CLI 合规性考评系统

> 基于Go语言的私有云环境自动化部署与合规性考评系统 V1.0

## 系统简介

OPS-CLI 是一款面向私有云（OpenStack）环境的命令行工具，提供：

- **一键初始化部署**：自动完成主机名、软件源、防火墙、时间同步、内核参数等基础设施配置
- **合规性自动检测**：内置硬件资源、网络连通、时间同步、安全基线等多维度探针
- **智能评分报告**：权重化打分引擎 + 终端彩色展示 + HTML 离线报告导出

## 项目结构

```
ops-cli/
├── main.go                     # 程序入口
├── go.mod                      # Go 模块定义
├── config.yaml                 # 示例配置文件
├── cmd/                        # CLI 命令定义
│   ├── root.go                 # 根命令与全局参数
│   ├── init_cmd.go             # init 子命令（自动化部署）
│   ├── check_cmd.go            # check 子命令（合规检测，支持按组件）
│   └── report_cmd.go           # report 子命令（报表生成）
├── pkg/
│   ├── config/
│   │   └── config.go           # YAML 配置解析与校验
│   ├── logger/
│   │   └── logger.go           # 分级日志系统
│   ├── models/
│   │   └── models.go           # 数据模型定义（含组件常量）
│   ├── utils/
│   │   └── utils.go            # 工具函数（权限校验/命令执行/文件操作）
│   ├── executor/               # 部署执行器模块
│   │   ├── hostname.go         # 主机名与网络配置
│   │   ├── yum.go              # Yum/Apt 软件源管理
│   │   ├── security.go         # 防火墙与 SELinux 管理
│   │   ├── chrony.go           # Chrony 时间同步编排
│   │   └── kernel.go           # 内核参数与资源限制调优
│   ├── checker/                # 合规检测探针模块
│   │   ├── hardware.go         # 硬件资源检测（CPU/内存/磁盘）
│   │   ├── repo.go             # 软件源连通性探测
│   │   ├── time.go             # 时间漂移精度检测
│   │   ├── security.go         # 安全基线状态检测
│   │   ├── network.go          # DNS 解析与网关连通检测
│   │   ├── openstack.go        # OpenStack 组件路由与通用探针
│   │   ├── keystone.go         # Keystone 认证服务检测
│   │   ├── glance.go           # Glance 镜像服务检测
│   │   ├── placement.go        # Placement 资源追踪检测
│   │   ├── nova.go             # Nova 计算服务检测
│   │   ├── neutron.go          # Neutron 网络服务检测
│   │   ├── cinder.go           # Cinder 块存储检测
│   │   ├── horizon.go          # Horizon 控制面板检测
│   │   └── swift.go            # Swift 对象存储检测
│   └── report/                 # 评分与报表模块
│       ├── score.go            # 权重打分引擎（支持组件维度）
│       ├── terminal.go         # 终端彩色大屏展示
│       └── html.go             # HTML 离线报告生成
```

## 快速开始

### 环境要求

- Go 1.21+（仅编译时需要）
- Linux 操作系统（CentOS 7/8, Ubuntu 18.04+ 等）
- Root 权限

### 编译

```bash
# 克隆项目
git clone <repo-url>
cd ops-cli

# 下载依赖
go mod tidy

# 编译为 Linux 可执行文件
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ops-cli main.go

# 编译完成后只需将 ops-cli 二进制文件和 config.yaml 拖入 Linux 即可
```

### 使用方式

```bash
# 查看帮助
./ops-cli --help

# 一键环境初始化部署
./ops-cli init -f config.yaml

# ======== 按组件逐步检测（教学模式） ========

# 1. 完成基础环境配置后，检测基础环境
./ops-cli check base -f config.yaml

# 2. 安装完 Keystone 后，检测认证服务
./ops-cli check keystone -f config.yaml

# 3. 安装完 Glance 后，检测镜像服务
./ops-cli check glance -f config.yaml

# 4. 安装完 Placement 后
./ops-cli check placement -f config.yaml

# 5. 安装完 Nova 后
./ops-cli check nova -f config.yaml

# 6. 安装完 Neutron 后
./ops-cli check neutron -f config.yaml

# 7. 安装完 Cinder 后
./ops-cli check cinder -f config.yaml

# 8. 安装完 Horizon 后
./ops-cli check horizon -f config.yaml

# 9. 安装完 Swift 后
./ops-cli check swift -f config.yaml

# 10. 全部安装完毕，综合检测评分
./ops-cli check all -f config.yaml

# ======== 报表生成 ========

# 生成考评报告（终端 + HTML）
./ops-cli report -f config.yaml

# 仅生成 HTML 报告
./ops-cli report -f config.yaml --format html

# 指定检测结果文件生成报告
./ops-cli report -f config.yaml -i /tmp/ops-cli-check-all.json
```

## 核心功能

### 1. 自动化部署 (ops-cli init)

| 步骤 | 功能 | 涉及文件 |
|------|------|----------|
| 1 | 主机名与 /etc/hosts 配置 | /etc/hostname, /etc/hosts |
| 2 | Yum/Apt 软件源替换与缓存重建 | /etc/yum.repos.d/ |
| 3 | 关闭防火墙与 SELinux | firewalld, /etc/selinux/config |
| 4 | Chrony 时间同步服务编排 | /etc/chrony.conf |
| 5 | 内核参数与资源限制调优 | /etc/sysctl.conf, /etc/security/limits.conf |

### 2. 合规性检测 (ops-cli check [component])

支持按 OpenStack 组件逐个检测或全量综合检测，适用于教学场景——学生每安装完一个组件后即可验证。

#### 基础环境检测 (check base)

| 探针 | 检测内容 | 判定标准 |
|------|----------|----------|
| CPU 检测 | 核数 | >= 配置最低值 |
| 内存检测 | 总容量 | >= 配置最低值 |
| 磁盘检测 | 根分区可用空间 | >= 配置最低值 |
| 软件源 | HTTP 可达性 | HTTP 2xx/3xx |
| 时间同步 | NTP 偏移量 | < 1ms |
| 防火墙 | 服务状态 | inactive |
| SELinux | 运行模式 | disabled/permissive |
| DNS | 域名解析 | 可解析到 IP |
| 网关 | Ping 连通性 | 丢包率 < 10% |

#### OpenStack 组件检测

| 组件 | 检测内容 | 权重 |
|------|----------|------|
| Keystone | httpd 服务、端口 5000、数据库、API、CLI(user list/service list) | 15% |
| Glance | glance-api 服务、端口 9292、数据库、API、CLI(image list)、镜像目录 | 10% |
| Placement | httpd 服务、端口 8778、数据库、API | 5% |
| Nova | nova-api/scheduler/conductor/vnc 服务、端口 8774/6080、数据库、API、计算节点注册 | 20% |
| Neutron | neutron-server/bridge-agent/dhcp/metadata/l3 服务、端口 9696、数据库、API | 15% |
| Cinder | cinder-api/scheduler/volume 服务、端口 8776、数据库、API、LVM 卷组 | 10% |
| Horizon | httpd 服务、端口 80、配置文件、Dashboard 可访问 | 5% |
| Swift | swift-proxy 服务、端口 8080、配置文件、API | 5% |

### 3. 评分报告 (ops-cli report)

- **多维度评分**：基础环境用分类权重，全量检测用组件权重，单组件归一化 100 分
- **组件权重**：总分 100 分，各 OpenStack 组件按重要性分配权重
- **致命项机制**：致命分类全部失败直接判 0 分
- **终端大屏**：ANSI 彩色输出，组件维度 + 分类维度双视图
- **HTML 报告**：环形得分图 + 组件得分卡 + 检测明细表 + 修复建议

## 配置说明

配置文件 `config.yaml` 包含以下区域：

1. **global**：全局参数（日志路径、日志级别）
2. **init**：部署参数（主机名、网络、软件源、安全基线、时间同步、内核参数）
3. **check**：基础检测阈值（硬件最低配、源地址、NTP 偏移上限、网络目标）
4. **openstack**：OpenStack 组件检测配置（控制节点 IP、认证信息、各组件端口/数据库/参数）
5. **score**：评分权重配置（分类权重 + 组件权重 + 致命项）
6. **report**：报表元信息（考生信息、课程名称、输出目录）

## 技术栈

- **Go 语言**：核心业务逻辑
- **Cobra**：CLI 命令框架
- **YAML**：配置管理
- **HTML/CSS**：报表渲染
- **os/exec**：系统命令调用
- **net/http**：HTTP 探测
- **net**：DNS 解析

## 许可证

MIT License
