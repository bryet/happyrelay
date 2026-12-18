package model

import (
	"time"
)

// KV 键值存储 (例如 dbver, 系统参数)
type KV struct {
	Key   string `gorm:"column:key;primaryKey;unique" json:"key"`
	Value string `gorm:"column:value" json:"value"`
}

func (KV) TableName() string { return "kvs" }

// Log 系统操作与业务日志
type Log struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
	Level     string    `gorm:"column:level" json:"level"`
	Context   string    `gorm:"column:context" json:"context"`
	Message   string    `gorm:"column:message" json:"message"`
	Data      string    `gorm:"column:data" json:"data"`
}

func (Log) TableName() string { return "logs" }

// User 用户主体
type User struct {
	ID                 uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt          time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at" json:"updated_at"`
	Username           string    `gorm:"column:username;unique" json:"username"`
	Password           string    `gorm:"column:password" json:"-"`
	MaxRules           int64     `gorm:"column:max_rules" json:"max_rules"`
	SpeedLimit         int64     `gorm:"column:speed_limit" json:"speed_limit"`
	IPLimit            int64     `gorm:"column:ip_limit" json:"ip_limit"`
	ConnectionLimit    int64     `gorm:"column:connection_limit" json:"connection_limit"`
	Banned             bool      `gorm:"column:banned" json:"banned"`
	Admin              bool      `gorm:"column:admin" json:"admin"`
	AllowDevice        bool      `gorm:"column:allow_device" json:"allow_device"`
	TelegramID         int64     `gorm:"column:telegram_id" json:"telegram_id"`
	TOTPSecret         string    `gorm:"column:totp_secret;not null;default:''" json:"-"`
	TOTPEnabled        bool      `gorm:"column:totp_enabled;not null;default:false" json:"totp_enabled"`
	TOTPRecoveryHashes string    `gorm:"column:totp_recovery_hashes;not null;default:''" json:"-"`
	Note               string    `gorm:"column:note" json:"note"`
	UsedRules          int64     `gorm:"-" json:"used_rules"`
}

func (User) TableName() string { return "users" }

// UserSession 用户会话凭据
type UserSession struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	UID         int64     `gorm:"column:uid" json:"uid"`
	Token       string    `gorm:"column:token;unique" json:"token"`
	TokenExpire int64     `gorm:"column:token_expire" json:"token_expire"`
}

func (UserSession) TableName() string { return "user_sessions" }

// ForwardRule 转发规则
type ForwardRule struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
	Name           string    `gorm:"column:name" json:"name"`
	UID            int64     `gorm:"column:uid" json:"uid"`
	Paused         bool      `gorm:"column:paused;not null;default:false" json:"paused"`
	ListenPort     int       `gorm:"column:listen_port" json:"listen_port"`
	DeviceGroupIn  int64     `gorm:"column:device_group_in" json:"device_group_in"`
	DeviceGroupOut int64     `gorm:"column:device_group_out" json:"device_group_out"`
	TrafficUsed    int64     `gorm:"column:traffic_used;not null;default:0" json:"traffic_used"`
	Config         string    `gorm:"column:config" json:"config"`
	Status         string    `gorm:"column:status" json:"status"`
}

func (ForwardRule) TableName() string { return "forward_rules" }

// DeviceGroup 节点设备组
type DeviceGroup struct {
	AccessMode         string    `gorm:"column:access_mode;not null;default:shared" json:"access_mode"`
	AllowedUserIDs     string    `gorm:"column:allowed_user_ids;not null;default:''" json:"allowed_user_ids"`
	ID                 uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt          time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at" json:"updated_at"`
	Name               string    `gorm:"column:name" json:"name"`
	Type               string    `gorm:"column:type" json:"type"` // "in", "out", "tunnel"
	Token              string    `gorm:"column:token" json:"token"`
	UID                int64     `gorm:"column:uid" json:"uid"`
	TrafficUsed        int64     `gorm:"column:traffic_used;not null;default:0" json:"traffic_used"`
	ConnectHost        string    `gorm:"column:connect_host" json:"connect_host"`
	PortRange          string    `gorm:"column:port_range" json:"port_range"`
	AllowedOut         string    `gorm:"column:allowed_out" json:"allowed_out"`
	Config             string    `gorm:"column:config" json:"config"`
	DownSec            int       `gorm:"column:down_sec;default:30" json:"down_sec"`
	FallbackGroup      int64     `gorm:"column:fallback_group" json:"fallback_group"`
	AllowedIn          string    `gorm:"column:allowed_in" json:"allowed_in"`
	Note               string    `gorm:"column:note" json:"note"`
	ShowOrder          int       `gorm:"column:show_order;default:0" json:"show_order"`
	HideStatus         int       `gorm:"column:hide_status;default:0" json:"hide_status"`
	AllowStreamReplace bool      `gorm:"column:allow_stream_replace;not null;default:false" json:"-"`
	DisplayProtocol    string    `gorm:"-" json:"display_protocol,omitempty"`
}

func (DeviceGroup) TableName() string { return "device_groups" }

// Statistic 统计指标
type Statistic struct {
	Type   string `gorm:"column:type;primaryKey;not null" json:"type"`
	Key    string `gorm:"column:key;primaryKey;not null" json:"key"`
	Time   int64  `gorm:"column:time;primaryKey;not null;index:idx_statistics_time" json:"time"`
	Number int64  `gorm:"column:number;not null" json:"number"`
}

func (Statistic) TableName() string { return "statistics" }

// UserNotificationSetting 用户通知选项
type UserNotificationSetting struct {
	UID     int64  `gorm:"column:uid;primaryKey;not null" json:"uid"`
	MsgType string `gorm:"column:msg_type;primaryKey;not null" json:"msg_type"`
	Channel int    `gorm:"column:channel;primaryKey;not null" json:"channel"`
	Mode    int    `gorm:"column:mode" json:"mode"`
	List    string `gorm:"column:list" json:"list"`
}

func (UserNotificationSetting) TableName() string { return "user_notification_settings" }

// ForwardRuleFolder 规则文件夹
type ForwardRuleFolder struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
	UID       int64     `gorm:"column:uid" json:"uid"`
	Name      string    `gorm:"column:name;not null" json:"name"`
}

func (ForwardRuleFolder) TableName() string { return "forward_rule_folders" }

// ForwardRuleFolderRel 规则与文件夹关联
type ForwardRuleFolderRel struct {
	FolderID uint `gorm:"column:folder_id;primaryKey" json:"folder_id"`
	RuleID   uint `gorm:"column:rule_id;primaryKey" json:"rule_id"`
}

func (ForwardRuleFolderRel) TableName() string { return "forward_rule_folder_rels" }

// DeviceGroupFolder 设备组文件夹
type DeviceGroupFolder struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
	Name      string    `gorm:"column:name;not null" json:"name"`
}

func (DeviceGroupFolder) TableName() string { return "device_group_folders" }

// DeviceGroupFolderRel 设备组与文件夹关联
type DeviceGroupFolderRel struct {
	FolderID  uint `gorm:"column:folder_id;primaryKey" json:"folder_id"`
	DGID      uint `gorm:"column:dg_id;primaryKey" json:"dg_id"`
	ShowOrder int  `gorm:"column:show_order" json:"show_order"`
}

func (DeviceGroupFolderRel) TableName() string { return "device_group_folder_rels" }

// AuditLog 管理员高危操作审计日志
type AuditLog struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt     time.Time `gorm:"column:created_at;index" json:"created_at"`
	AdminID       uint      `gorm:"column:admin_id;index" json:"admin_id"`
	AdminUsername string    `gorm:"column:admin_username;index" json:"admin_username"`
	Action        string    `gorm:"column:action;index" json:"action"`
	TargetType    string    `gorm:"column:target_type" json:"target_type"`
	TargetID      string    `gorm:"column:target_id" json:"target_id"`
	Detail        string    `gorm:"column:detail" json:"detail"`
	IP            string    `gorm:"column:ip" json:"ip"`
}

func (AuditLog) TableName() string { return "audit_logs" }

// AllModels 返回需要自动迁移的所有模型切片
func AllModels() []interface{} {
	return []interface{}{
		&KV{},
		&TrafficStream{},
		&TrafficInbox{},
		&Log{},
		&AuditLog{},
		&User{},
		&UserSession{},
		&ForwardRule{},
		&DeviceGroup{},
		&Statistic{},
		&UserNotificationSetting{},
		&ForwardRuleFolder{},
		&ForwardRuleFolderRel{},
		&DeviceGroupFolder{},
		&DeviceGroupFolderRel{},
	}
}
