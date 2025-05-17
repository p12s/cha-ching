# Cha-Ching 💰
面向IT专业人士的多源收入自动追踪器  
追踪计划付款并提升心情的通知系统！

## 什么是"Cha-Ching"？
术语`cha-ching`模仿收银机的声音，象征着成功的交易或收入。在这个项目中，它代表着财务成就的庆祝——无论是工资、自由职业收入还是投资回报。

> 听到"cha-ching"了吗？那是钱到账的声音！

## 🚀 主要功能

1. 多源追踪
    - 汇总来自工资、自由职业项目、投资和副业的收入数据
    - 适应动态付款时间表（无需固定日期）
2. 实时通知
    - 资金到账时发送Telegram提醒
    - 可自定义重要更新的阈值
3. 激励系统
    - 突出显示每日收入成就
    - 追踪财务目标进度
4. 状态监控
    - 服务器提供/health端点进行状态检查
    - 客户端执行定期检查（默认：每5秒）
5. 可扩展架构
    - 模块化Go后端确保可靠性
    - 轻量级客户端实现无缝集成

## 🔧 开始使用
### 前提条件
- Go 1.20+
- Telegram机器人令牌（用于通知）

### 配置
- 在.env中设置环境变量：
```bash
TELEGRAM_BOT_TOKEN=你的机器人令牌
TELEGRAM_CHAT_ID=你的聊天ID
CHECK_INTERVAL_SECONDS=5
```

### 构建和运行
- 服务器
```bash
cd server
go build -o cha-ching-server
./cha-ching-server
```
- 客户端
```bash
cd client
go build -o cha-ching-client
./cha-ching-client
```

## 📦 API参考

- 状态检查  
GET /health  
响应：  
```json
{
  "status": "ok",
  "timestamp": "2023-09-20T12:34:56Z"
}
```

## 📐 架构概览

```
[收入来源]  
       ↓  
[Cha-Ching 服务器] → [状态监控]  
       ↓  
[Cha-Ching 客户端] → [Telegram通知]  
```

## 🤝 参与贡献
欢迎您的贡献！

## 📄 许可证
本项目采用MIT许可证——详情请查看[LICENSE](LICENSE)文件。

---  
使用`Cha-Ching`，即使每秒40万收入已成为常态，通知依然能让你感到愉悦 ✈️🚀 