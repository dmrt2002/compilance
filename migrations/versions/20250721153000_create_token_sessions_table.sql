
-- +goose Up
-- +goose StatementBegin
CREATE TABLE token_sessions (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  session_id VARCHAR(191) NOT NULL UNIQUE,
  employee_id VARCHAR(191) DEFAULT NULL COMMENT 'Employee ID for identification and security',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  expires_at DATETIME NOT NULL,
  user_agent VARCHAR(191) DEFAULT NULL COMMENT 'User agent string from the client browser/application',
  ip_address VARCHAR(191) DEFAULT NULL COMMENT 'Client IP address',
  device_type VARCHAR(191) DEFAULT NULL COMMENT 'Device type (mobile, desktop, tablet, etc.)',
  platform VARCHAR(191) DEFAULT NULL COMMENT 'Operating system or platform',
  is_active BOOLEAN NOT NULL DEFAULT TRUE COMMENT 'Whether the session is currently active',
  last_accessed_at DATETIME DEFAULT NULL COMMENT 'Last time the session was used'
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS token_sessions;
-- +goose StatementEnd
