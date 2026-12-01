# LLM-Trading-Platform

A Go-based backend for a second-hand trading platform with LLM integration.

> **Project Notice**
> This repository is a personal learning and portfolio project: a second-hand trading platform backend built with Go and LLM integration. It is intended solely for learning, technical demonstration, and job-application purposes. The architecture and implementation have been simplified to some extent and may differ from real-world production development. The project has not undergone full production-grade security auditing, stress testing, or compliance review, and should not be regarded as production-ready.
>
> No real user data, private information, or production credentials are intentionally included in this repository. Any third-party API keys (e.g., LLM service keys) must be configured locally via environment variables and must not be committed. The author makes no warranties regarding the completeness, security, or suitability of this project, and assumes no responsibility for any consequences arising from its use.

> **專案說明**
> 本倉庫是一個基於 Go 並整合 LLM 的二手交易平台後端個人學習與求職作品集專案，僅用於學習、技術演示和求職展示。專案的架構與實作經過一定簡化，可能與實際生產開發有所出入；專案未經過完整的生產級安全稽核、壓力測試或合規審查，不應被視為可直接投入生產環境的系統。
>
> 本倉庫有意不包含任何真實使用者資料、隱私資訊或生產環境金鑰。任何第三方 API Key（如 LLM 服務金鑰）均需在本地透過環境變數設定，不得提交至倉庫。作者不對本專案的完整性、安全性或適用性作任何保證，亦不對因使用本專案產生的任何後果承擔責任。

## Project Structure / 專案結構

| Directory             | Description (English)                    | 說明（繁體中文）          |
| --------------------- | ---------------------------------------- | ------------------------- |
| `api`                 | API definitions (Controller layer)       | 介面定義（Controller 層） |
| `cmd`                 | Application entry point                  | 程式啟動入口              |
| `conf`                | Configuration files                      | 設定檔                    |
| `middleware`          | Application middleware                   | 應用中介層                |
| `pkg/ctl`             | Unified response wrapper                 | 統一回應封裝              |
| `pkg/e`               | Business status code definitions         | 業務狀態碼封裝            |
| `pkg/util`            | Utility functions (logging, etc.)        | 工具函式（日誌列印等）    |
| `repository`          | Storage layer root                       | 儲存層總目錄              |
| `repository/cache`    | Redis cache                              | Redis 快取                |
| `repository/db`       | MySQL persistence layer                  | MySQL 持久層              |
| `repository/db/dao`   | DAO layer for database operations        | 資料庫操作 DAO 層         |
| `repository/db/model` | Model layer for database table schemas   | 資料庫表結構 Model 層     |
| `routes`              | Route registration and handling          | 路由註冊與處理            |
| `service`             | Service implementations (business logic) | 介面函式實作（業務邏輯）  |
| `types`               | Request/response struct definitions      | 請求／回應結構體定義      |



