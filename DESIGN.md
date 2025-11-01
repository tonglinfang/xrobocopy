# xrobocopy 高性能斷點續傳檔案拷貝工具設計書

## 1. 背景與目標
- 參照 `03.large file finder` 專案的簡潔 CLI 體驗與 Go 單檔實作風格，設計一個類似 Robocopy 的檔案拷貝工具，命名為 **xrobocopy**。
- 主要服務於跨磁碟／跨主機的大檔同步場景，需在遭遇中斷時能夠快速續傳，降低重複 I/O。
- 針對複雜與不穩定的網路環境，提供高效率且安全的資料拷貝能力，確保 WAN/VPN/雲端混合環境也能穩定工作。
- 以 Go 開發（單一可執行檔 deploy 方式），優先支援 Windows 與 Linux。

### Robocopy 優勢繼承與弱點改善
| Robocopy 優勢 | xrobocopy 承襲方式 |
| --- | --- |
| 多執行緒平行拷貝 | 預設依 CPU 數啟動 worker，並支援使用者設定。 |
| Restartable Mode／斷點續傳 | 引入 chunk 級 resume store，提升可靠性。 |
| 完整屬性保留（時間戳、ACL） | 平台抽象層複製 metadata，確保跨平台一致。 |
| 詳細日誌輸出與報告 | Reporter 模組提供進度列＋摘要報告。 |
| 篩選/包含條件 | 支援 include/exclude、大小、時間條件。 |

| Robocopy 弱點 | xrobocopy 改善策略 |
| --- | --- |
| 網路不穩時吞吐量波動大、易超時 | Network Monitor 動態調整 worker / chunk / retry backoff。 |
| 缺乏傳輸加密 | 提供 `--secure-channel`（TLS/SSH 隧道）與端到端 hash 驗證。 |
| 日誌定位錯誤不易 | 結構化 log、事件代碼、可選 JSON 輸出。 |
| 重試策略固定、無延遲上限 | 可設定 `--retry`, `--retry-interval`, `--retry-backoff-max`。 |
| 續傳僅支持整檔 | chunk bitmap 只重複尚未完成區段，減少 I/O 重複。 |

## 2. 功能需求
1. **基本拷貝**
   - `source` → `destination`（目錄對目錄或檔案對目錄）。
   - 支援多層次遞迴拷貝、保留資料夾結構。
2. **斷點續傳**
   - 針對尚未完成的檔案保存中繼資訊（檔案大小、已校驗區段、最後更新時間等）。
   - 當再次執行相同指令時，從未完成片段接續。
3. **高效能**
   - 可設定並行 worker 數（預設依 CPU 數）。
   - 單檔採分塊（chunk）拷貝＋平行校驗。
4. **可靠性與安全**
   - 提供重試策略（預設 3 次，間隔遞增）。
   - 命令完成後輸出摘要報告（成功、略過、失敗檔案數）。
   - 可選安全通道（TLS/SSH）與傳輸加密，支援雙向驗證。
5. **過濾條件**
   - 包含/排除檔案模式（glob/wildcard）。
   - 選擇性依檔案大小與修改時間篩選。
6. **日誌與統計**
   - 支援 `--log-level`（info/debug）。
   - 進度條或簡要百分比輸出。
7. **模擬模式**
   - `--dry-run` 顯示即將拷貝的清單與預估耗時，不實際寫入。

## 3. 非功能性需求
- **效能**：在 SSD → SSD 大檔傳輸時，吞吐量應接近磁碟理論極限（>80% raw throughput）。
- **可恢復性**：在非預期終止後重新啟動，最多重複拷貝一個 chunk。
- **可移植性**：Go 1.21+，無第三方 native 依賴。
- **可觀測性**：清晰 log，便於追查瓶頸與錯誤。
- **安全性**：內建 TLS/SSH 加密選項，支援中繼資料完整性驗證。
- **網路友善**：能適應高延遲、抖動、頻寬受限與防火牆受限的環境。

## 4. 介面設計
```bash
xrobocopy \
  --source "D:\\media" \
  --dest   "/mnt/backup/media" \
  --workers 8 \
  --chunk-size 16MB \
  --resume-db ".xrobocopy/state.db" \
  --include "*.mp4" --exclude "*.tmp" \
  --retry 5 --retry-interval 2s \
  --retry-backoff-max 30s \
  --bandwidth-limit 200MB \
  --secure-channel tls \
  --dry-run
```

### 主要旗標
| 旗標 | 說明 |
| ---- | ---- |
| `--source`, `--dest` | 必填路徑。 |
| `--workers` | 平行檔案 worker 數。 |
| `--chunk-size` | 單檔切塊大小，預設 8 MB。 |
| `--resume-db` | 續傳狀態檔（BoltDB / SQLite / JSONL）。 |
| `--include`, `--exclude` | 支援多次指定。 |
| `--retry`, `--retry-interval` | 失敗重試策略。 |
| `--retry-backoff-max` | 最大退避時長，避免長時間停滯。 |
| `--dry-run` | 僅列出操作、不寫入。 |
| `--log-level` | `info`（預設）、`debug`。 |
| `--bandwidth-limit` | 限制平均頻寬，避免塞滿網路。 |
| `--secure-channel` | `none|tls|ssh`，提供加密與驗證。 |
| `--verify` | `none|size|hash`，控制傳輸校驗強度。 |

## 5. 系統架構
```
┌────────────┐   ┌────────────┐   ┌──────────────┐   ┌────────────┐   ┌───────────────┐
│ CLI Parser │ → │ Planner    │ → │ Worker Pool  │ → │ Reporter   │ → │ Secure Channel │
└────────────┘   └────────────┘   └──────────────┘   └────────────┘   └───────────────┘
        │               │                  │                  │                 │
        │               │                  ↓                  │                 │
        │               │           ┌──────────────┐         │                 │
        │               └────────→ │ Resume Store │ ←───────┘                 │
        │                           └──────────────┘                           │
        │                                                                     ↓
        └─────────────────────────────────────────────────────┬───────────────┘
                                                              │
                                                        ┌──────────────┐
                                                        │ Net Monitor  │
                                                        └──────────────┘
```

### 模組說明
1. **CLI Parser**：使用 `flag` 或 `spf13/pflag` 解析參數，輸出 `Config`。
2. **Planner**：
   - 遍歷來源路徑建立任務（沿用 `03` 專案的 `filepath.WalkDir` 風格）。
   - 套用 include/exclude 規則。
   - 查詢 Resume Store，跳過已完成檔案或縮小 chunk 範圍。
3. **Worker Pool**：
   - 檔案級 parallel：每個 worker 按 chunk 讀寫。
   - 單檔 chunk pipeline：`ReadChunk -> Hash -> Write -> Flush -> Verify`。
4. **Resume Store**：
   - 輕量 key-value 格式：`<relative-path>` → `{size, modTime, completedChunks bitmap}`。
   - 可選 BoltDB（單檔、內嵌），寫入採批次 flush。
5. **Reporter**：
   - 接收事件（開始/完成/失敗）並更新進度列。
   - 結束時輸出統計 JSON / 表格。
6. **Secure Channel**：
   - 依設定建立 TLS/SSH 連線，提供雙向驗證與資料加密。
   - 可與現有 VPN/SSH 路徑共存，並支援 session keep-alive。
7. **Network Monitor**：
   - 收集 RTT、吞吐量、錯誤率訊號，調整 worker/重試/頻寬限制。
   - 於高延遲環境自動增大 chunk 大小、降低同時連線數。

## 6. 資料流程
1. 啟動時載入/建立 Resume DB。
2. 建立 Secure Channel（若啟用），並啟動 Network Monitor 收集基準。
3. 遍歷來源建立檔案佇列，對每個檔案計算 chunk 列表。
4. 將 chunk 任務分派給 worker，worker 會：
   - 使用 `os.Open` + `ReadAt` / `WriteAt` 確保 thread-safe。
   - 計算 chunk hash（可選 CRC32 或 xxHash）供完整性驗證。
   - 成功後向 Resume Store 更新 bitmap。
5. Network Monitor 依據即時指標調整 worker 數、sleep、頻寬限制。
6. 所有 chunk 完成後，執行最終 metadata 同步（修改時間／權限／屬性）並關閉 secure session。

## 7. 關鍵技術點
- **高效 I/O**：使用 `bufio.Reader` + `ReadAt`，減少鎖爭用；對 SSD 可啟用 `O_DIRECT`（平台判斷）。
- **Chunk 控制**：預設 8 MB；對小檔案 (< chunk) 走單次複製。
- **續傳策略**：以 `modTime` + `size` 校驗檔案是否變動，若變動則重置紀錄。
- **一致性校驗**：可選 `--verify none|size|hash`。
- **安全傳輸**：使用 `crypto/tls` 或內建 SSH client 建立安全通道，支援憑證輪替。
- **網路動態調整**：自適應 worker、chunk、retry backoff，降低 WAN 抖動影響。
- **錯誤恢復**：worker 層內部重試；連續失敗則 escalate 至 Reporter。

## 8. 日誌與可觀測性
- 標準輸出顯示摘要、stderr 輸出詳細 log。
- 可選 `--progress=bar|summary|quiet`。
- 重要事件（resume、retry、skip）寫入 Resume DB 旁的 rolling log。
- Network Monitor 狀態（RTT、Throughput、Loss）可輸出到 JSON 供 Prometheus/ELK 收集。

## 9. 測試計畫
1. **單元測試**
   - 路徑過濾器、佇列產生器、resume 資料結構、chunk 驗證。
2. **整合測試**
   - 使用臨時目錄模擬中斷：先複製一半、強制 terminate、再次啟動驗證續傳。
   - 大量小檔案例（>10k 檔）。
   - 透過 netem/docker 模擬高延遲、高 loss、限頻環境，驗證 Network Monitor 響應。
3. **效能測試**
   - 於本機 SSD/SSD、SSD/HDD 組合測 throughput。
   - 觀察不同 worker/chunk-size 的吞吐曲線。
   - 啟用 TLS/SSH 後量測 CPU 與吞吐量影響。

## 10. 實作路線
1. 建立 CLI + Config。
2. 實作 Resume Store（BoltDB wrapper）。
3. 完成 Planner 與過濾器。
4. 實作 Worker Pool 與 chunk pipeline。
5. 加入 reporter＋進度列。
6. 撰寫測試、補充文件與建置腳本。

## 11. 開發風險與對策
- **大檔記憶體佔用**：確保 chunk buffer 循環重用，限制並行 chunk 數。
- **檔案權限差異**：實作平台抽象，針對 Windows ACL 與 Linux chmod 分開處理。
- **DB 損毀**：提供 `--resume-reset` 清除狀態；寫入時使用 `Sync` 確保安全。

---
此設計書完成後，將依據上述路線實作 `xrobocopy` 可執行檔，以滿足高性能、可續傳、在複雜網路環境中亦能安全穩定的檔案拷貝需求。
