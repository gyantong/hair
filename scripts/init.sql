-- =============================================
-- 发型会员管理系统 - 数据库初始化脚本
-- 数据库: SQLite3
-- 说明: 此脚本为手动初始化使用，程序启动时会自动迁移
-- =============================================

-- 会员表
CREATE TABLE IF NOT EXISTS members (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    gender TEXT DEFAULT '男',
    age INTEGER DEFAULT 0,
    phone TEXT DEFAULT '',
    balance REAL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 交易记录表
CREATE TABLE IF NOT EXISTS transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    member_id INTEGER NOT NULL,
    amount REAL NOT NULL,
    type TEXT NOT NULL CHECK(type IN ('recharge', 'deduction')),
    remark TEXT DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (member_id) REFERENCES members(id) ON DELETE CASCADE
);

-- 为交易表的 member_id 创建索引
CREATE INDEX IF NOT EXISTS idx_transactions_member_id ON transactions(member_id);

-- 系统设置表
CREATE TABLE IF NOT EXISTS system_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    phone TEXT DEFAULT '',
    email TEXT DEFAULT '',
    default_deduction REAL DEFAULT 30.0,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 系统日志表
CREATE TABLE IF NOT EXISTS system_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    action TEXT NOT NULL,
    detail TEXT DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 初始化默认系统设置（仅在表为空时插入）
INSERT INTO system_settings (phone, email, default_deduction)
SELECT '', '', 30.0
WHERE NOT EXISTS (SELECT 1 FROM system_settings);
