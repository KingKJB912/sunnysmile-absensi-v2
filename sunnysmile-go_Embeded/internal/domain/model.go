// Package domain berisi model data lintas layer.
package domain

import "time"

type Settings struct {
	JamMasuk        string
	ToleransiMenit  int
	JamPulang       string
	CooldownSeconds int
	ClinicName      string
	Address         string
	Phone           string
	ReportSignature string
	PublicWelcome   string
	PublicTagline   string
	PublicShowName  bool
	PublicNote      string
}

type Staff struct {
	ID           int64
	UID          string
	Name         string
	Phone        string
	EmployeeCode string
	Position     string
	Active       bool
	JoinDate     time.Time
}

type PublicTap struct {
	ID       int64
	Name     string
	Position string
	At       time.Time
}

type Attendance struct {
	ID           int64
	StaffID      int64
	WorkDate     time.Time
	Status       string
	CheckIn      *time.Time
	CheckOut     *time.Time
	LateMinutes  int
	EarlyMinutes int
	Note         string
}

type Admin struct {
	ID                int64
	Username          string
	DisplayName       string
	Role              string
	Active            bool
	PasswordHash      string
	PasswordChangedAt *time.Time
	CreatedAt         time.Time
	LastLoginAt       *time.Time
}

type Session struct {
	ID        int64
	UserAgent string
	IP        string
	CreatedAt time.Time
	ExpiresAt time.Time
	Current   bool
}

type AuditLog struct {
	ID        int64
	AdminID   *int64
	AdminName string
	Action    string
	Entity    string
	EntityID  string
	Detail    string
	IP        string
	CreatedAt time.Time
}

type StaffStatus struct {
	StaffID      int64
	Name         string
	UID          string
	Status       string // "" = belum absen
	CheckIn      *time.Time
	CheckOut     *time.Time
	LateMinutes  int
	EarlyMinutes int
}

type AttendanceRow struct {
	Attendance
	StaffName string
	UID       string
}

type ReportRow struct {
	StaffID       int64
	Name          string
	Position      string
	Hadir         int
	Sakit         int
	Izin          int
	Cuti          int
	LateDays      int
	LateMinutes   int
	EarlyDays     int
	EarlyMinutes  int
	TotalHours    float64
	ScheduledDays int
	Alpha         int
	Rate          float64
}

type Device struct {
	ID              string
	Name            string
	Location        string
	Mode            string
	Direction       string
	LastSeen        *time.Time
	Online          bool
	Active          bool
	FirmwareVersion string
}

// DeviceOnlineWindow = ambang "online" di UI; DeviceHeartbeat = jeda tulis last_seen.
// Heartbeat harus jauh lebih kecil dari window agar status tidak berkedip.
const (
	DeviceOnlineWindow = 30 * time.Second
	DeviceHeartbeat    = 10 * time.Second
)

type Schedule struct {
	ID        int64
	StaffID   int64
	StaffName string
	UID       string
	WorkDate  time.Time
	StartTime string
	EndTime   string
	Kind      string
	Note      string
}

type Holiday struct {
	Date time.Time
	Name string
}
