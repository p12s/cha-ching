[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![CI](https://github.com/p12s/cha-ching/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/p12s/cha-ching/actions/workflows/ci.yml)

# Cha-Ching 💰
Automated multi-source income tracker for IT professionals  
Monitors irregular payment schedules, delivers real-time financial updates, and enhances motivation through achievement-based notifications.

## What is "Cha-Ching"?
The term `cha-ching` mimics the ding-ding sound of a cash register, symbolizing successful transactions or income receipt. In this project, it represents the celebration of financial milestones — whether salary, freelance payments, or investment returns.

> Hear that cha-ching? That's the sound of your side hustle paying off!

## 🚀 Key Features

1. Multi-Source Tracking
    - Aggregates income data from salaries, freelance gigs, investments, and side projects
    - Adapts to dynamic payment schedules (no fixed dates required)
2. Real-Time Notifications
    - Pushes alerts to Telegram when funds arrive
    - Customizable thresholds for meaningful updates
3. Motivational Framework
    - Highlights daily earnings achievements
    - Tracks progress toward financial goals
4. Health Monitoring
    - Server exposes /health endpoint for status checks
    - Client performs periodic health checks (default: every 5 seconds)
5. Scalable Architecture
    - Modular Go backend for reliability
    - Lightweight client for seamless integration

## 🔧 Getting Started
### Prerequisites
- Go 1.20+
- Telegram Bot Token (for notifications)

### Configuration
- Set environment variables in .env:
```bash
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=your_chat_id
CHECK_INTERVAL_SECONDS=5
```

### Build & Run
- Server
```bash
cd server
go build -o cha-ching-server
./cha-ching-server
```
- Client
```bash
cd client
go build -o cha-ching-client
./cha-ching-client
```

## 📦 API Reference

- Health Check  
GET /health  
Response:  
```json
{
  "status": "ok",
  "timestamp": "2023-09-20T12:34:56Z"
}
```

## 📐 Architecture Overview

```
[Income Sources]  
      ↓  
[Cha-Ching Server] → [Health Monitoring]  
      ↓  
[Cha-Ching Client] → [Telegram Notifications]  
```

## 🤝 Contributing
Contributions are welcome!

## 📄 License
This project is licensed under the MIT License – see the [LICENSE](LICENSE) file for details.

---  
`Cha-Ching` keeps notifications exciting — even when earning 10k daily feels like business as usual ✈️🚀.
