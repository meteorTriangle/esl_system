package enums

type SyncStatus string

const (
	SyncStatusPending SyncStatus = "pending" // 等待推送
	SyncStatusSending SyncStatus = "sending" // WSManager 推送中
	SyncStatusSynced  SyncStatus = "synced"  // 標籤已成功更新
	SyncStatusFailed  SyncStatus = "failed"  // 推送失敗（重試次數耗盡）
)

func (s SyncStatus) IsValid() bool {
	switch s {
	case SyncStatusPending, SyncStatusSending, SyncStatusSynced, SyncStatusFailed:
		return true
	}
	return false
}

func (s SyncStatus) String() string { return string(s) }
