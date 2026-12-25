package storage

import (
	"fmt"
	"os"
	"sort"
	"time"
)

// SaveRecord persists a monitoring record
func (d *DB) SaveRecord(r *MonitorRecord) error {
	return d.conn.Create(r).Error
}

// GetHistory fetches records for a specific target within a time range.
// Optimization: We exclude TraceJson to reduce I/O for general charts.
func (d *DB) GetHistory(target string, start, end time.Time) ([]MonitorRecord, error) {
	var records []MonitorRecord

	err := d.conn.Model(&MonitorRecord{}).
		Select("id, created_at, target, latency_ms, packet_loss, speed_up, speed_down"). // Exclude TraceJson
		Where("target = ? AND julianday(created_at) BETWEEN julianday(?) AND julianday(?)", target, start.UTC(), end.UTC()).
		Find(&records).Error
	if err != nil {
		return records, err
	}

	// SQLite's date functions normalize offsets but round sub-millisecond
	// timestamps. Filter and order by the decoded instants for exact bounds.
	filtered := records[:0]
	for _, record := range records {
		if !record.CreatedAt.Before(start) && !record.CreatedAt.After(end) {
			filtered = append(filtered, record)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
			return filtered[i].ID < filtered[j].ID
		}
		return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
	})
	return filtered, nil
}

// GetRecordDetail fetches the full record including TraceJson by ID
func (d *DB) GetRecordDetail(id uint) (*MonitorRecord, error) {
	var r MonitorRecord
	err := d.conn.First(&r, id).Error
	return &r, err
}

// GetLatestRecord fetches the most recent record for a target
func (d *DB) GetLatestRecord(target string) (*MonitorRecord, error) {
	var r MonitorRecord
	err := d.conn.
		Where("target = ?", target).
		Order("created_at desc").
		Limit(1).
		First(&r).Error
	return &r, err
}

// GetLatestTrace fetches the most recent record that includes traceroute data
func (d *DB) GetLatestTrace(target string) (*MonitorRecord, error) {
	var r MonitorRecord
	err := d.conn.
		Where("target = ? AND trace_json IS NOT NULL AND trace_json != ''", target).
		Order("created_at desc").
		Limit(1).
		First(&r).Error
	return &r, err
}

// TargetStatus represents the merged latest probe metrics for a target
type TargetStatus struct {
	Latency   float64    `json:"latency"`
	Loss      float64    `json:"loss"`
	SpeedDown float64    `json:"speed_down"`
	SpeedUp   float64    `json:"speed_up"`
	UpdatedAt *time.Time `json:"updated_at"`
}

// GetLatestStatus retrieves the combined latest ping and speed metrics for a target
func (d *DB) GetLatestStatus(target string) TargetStatus {
	var status TargetStatus

	// 1. Get latest ping/trace record
	var pingRec MonitorRecord
	if err := d.conn.
		Where("target = ? AND speed_down = 0 AND speed_up = 0", target).
		Order("created_at desc").
		Limit(1).
		First(&pingRec).Error; err == nil {
		status.Latency = pingRec.LatencyMs
		status.Loss = pingRec.PacketLoss
		status.UpdatedAt = &pingRec.CreatedAt
	}

	// 2. Get latest speed record
	var speedRec MonitorRecord
	if err := d.conn.
		Where("target = ? AND (speed_down > 0 OR speed_up > 0)", target).
		Order("created_at desc").
		Limit(1).
		First(&speedRec).Error; err == nil {
		status.SpeedDown = speedRec.SpeedDown
		status.SpeedUp = speedRec.SpeedUp
		if status.UpdatedAt == nil || speedRec.CreatedAt.After(*status.UpdatedAt) {
			status.UpdatedAt = &speedRec.CreatedAt
		}
	}

	// Fallback if neither found specifically
	if status.UpdatedAt == nil {
		if rec, err := d.GetLatestRecord(target); err == nil {
			status.Latency = rec.LatencyMs
			status.Loss = rec.PacketLoss
			status.SpeedDown = rec.SpeedDown
			status.SpeedUp = rec.SpeedUp
			status.UpdatedAt = &rec.CreatedAt
		}
	}

	return status
}

// GetSetting retrieves a setting value by key
func (d *DB) GetSetting(key, defaultValue string) string {
	var s SystemSetting
	if err := d.conn.Where("key = ?", key).First(&s).Error; err != nil {
		return defaultValue
	}
	return s.Value
}

// SetSetting saves or updates a setting
func (d *DB) SetSetting(key, value string) error {
	s := SystemSetting{
		Key:       key,
		Value:     value,
		UpdatedAt: time.Now(),
	}
	return d.conn.Save(&s).Error
}

// --- Target Management ---

// CreateTarget inserts a new target. Returns error if address already exists.
func (d *DB) CreateTarget(t *Target) error {
	return d.conn.Create(t).Error
}

// UpdateTarget updates an existing target by ID.
// Update the editable fields explicitly, including false and empty values.
// Probe errors are managed separately by the monitoring service.
func (d *DB) UpdateTarget(t *Target) error {
	if t.ID == 0 {
		return fmt.Errorf("cannot update target without ID")
	}
	return d.conn.Model(t).Select("name", "address", "desc", "enabled", "probe_type", "probe_config").Updates(t).Error
}

// SaveTarget creates or updates a target based on whether ID is set.
// WARNING: For updates, prefer UpdateTarget to avoid GORM Save() pitfalls.
func (d *DB) SaveTarget(t *Target) error {
	if t.ID == 0 {
		return d.conn.Create(t).Error
	}
	return d.conn.Save(t).Error
}

// GetTargetByID retrieves a target by its ID
func (d *DB) GetTargetByID(id uint) (*Target, error) {
	var t Target
	err := d.conn.First(&t, id).Error
	return &t, err
}

func (d *DB) DeleteTarget(id uint) error {
	return d.conn.Delete(&Target{}, id).Error
}

func (d *DB) GetTargets(onlyEnabled bool) ([]Target, error) {
	var targets []Target
	query := d.conn.Model(&Target{})
	if onlyEnabled {
		query = query.Where("enabled = ?", true)
	}
	err := query.Find(&targets).Error
	return targets, err
}

// UpdateTargetError updates the last_error and last_error_at fields for a target
func (d *DB) UpdateTargetError(address string, errMsg string) error {
	now := time.Now()
	return d.conn.Model(&Target{}).
		Where("address = ?", address).
		Updates(map[string]interface{}{
			"last_error":    errMsg,
			"last_error_at": now,
		}).Error
}

// ClearTargetError clears the error fields for a target (on successful probe)
func (d *DB) ClearTargetError(address string) error {
	return d.conn.Model(&Target{}).
		Where("address = ?", address).
		Updates(map[string]interface{}{
			"last_error":    "",
			"last_error_at": nil,
		}).Error
}

// --- User Management (Phase 13) ---

func (d *DB) GetUser(username string) (*User, error) {
	var u User
	err := d.conn.Where("username = ?", username).First(&u).Error
	return &u, err
}

// GetFirstUser returns the first user in the database (single-user system)
func (d *DB) GetFirstUser() (*User, error) {
	var u User
	err := d.conn.First(&u).Error
	return &u, err
}

// UpdateUserPassword updates the password for a specific user ID
// This avoids GORM's Save() which can INSERT if ID is missing
func (d *DB) UpdateUserPassword(userID uint, hashedPassword string) error {
	return d.conn.Model(&User{}).Where("id = ?", userID).Update("password", hashedPassword).Error
}

func (d *DB) SaveUser(u *User) error {
	return d.conn.Save(u).Error
}

// CreateFirstUser atomically creates the sole initial administrator.
// SQLite serializes the single write statement even across concurrent requests.
func (d *DB) CreateFirstUser(u *User) (bool, error) {
	result := d.conn.Exec(
		"INSERT INTO users (created_at, username, password) SELECT ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM users)",
		time.Now().UTC(), u.Username, u.Password,
	)
	return result.RowsAffected == 1, result.Error
}

func (d *DB) HasAnyUser() (bool, error) {
	var count int64
	err := d.conn.Model(&User{}).Count(&count).Error
	return count > 0, err
}

// --- Database Management ---

// DatabaseStats returns database statistics
type DatabaseStats struct {
	SizeBytes     int64  `json:"size_bytes"`
	SizeHuman     string `json:"size_human"`
	RecordCount   int64  `json:"record_count"`
	TargetCount   int64  `json:"target_count"`
	OldestRecord  string `json:"oldest_record,omitempty"`
	NewestRecord  string `json:"newest_record,omitempty"`
	RetentionDays int    `json:"retention_days"`
}

// GetDatabaseStats returns statistics about the database
func (d *DB) GetDatabaseStats(dbPath string, retentionDays int) (*DatabaseStats, error) {
	stats := &DatabaseStats{RetentionDays: retentionDays}

	// File size
	if fi, err := os.Stat(dbPath); err == nil {
		stats.SizeBytes = fi.Size()
		stats.SizeHuman = formatBytes(fi.Size())
	}

	// Record count
	d.conn.Model(&MonitorRecord{}).Count(&stats.RecordCount)

	// Target count
	d.conn.Model(&Target{}).Count(&stats.TargetCount)

	// Oldest and newest records
	var oldest, newest MonitorRecord
	if d.conn.Model(&MonitorRecord{}).Order("created_at ASC").First(&oldest).Error == nil {
		stats.OldestRecord = oldest.CreatedAt.Format(time.RFC3339)
	}
	if d.conn.Model(&MonitorRecord{}).Order("created_at DESC").First(&newest).Error == nil {
		stats.NewestRecord = newest.CreatedAt.Format(time.RFC3339)
	}

	return stats, nil
}

// CleanOldRecords deletes records older than the specified number of days
func (d *DB) CleanOldRecords(days int) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -days)
	result := d.conn.Where("created_at < ?", cutoff).Delete(&MonitorRecord{})
	return result.RowsAffected, result.Error
}

// VacuumDatabase runs VACUUM to reclaim space
func (d *DB) VacuumDatabase() error {
	return d.conn.Exec("VACUUM").Error
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
