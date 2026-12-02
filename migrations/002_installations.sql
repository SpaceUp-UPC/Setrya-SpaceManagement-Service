CREATE TABLE IF NOT EXISTS installation_requests (
    id              VARCHAR(36) PRIMARY KEY,
    client_id       BIGINT NOT NULL,
    implementer_id  BIGINT NOT NULL,
    space_id        VARCHAR(64) NOT NULL,
    details         TEXT NOT NULL,
    status          VARCHAR(16) NOT NULL,
    created_at      DATETIME(6) NOT NULL,
    updated_at      DATETIME(6) NOT NULL,
    INDEX idx_installation_requests_client (client_id, created_at),
    INDEX idx_installation_requests_implementer (implementer_id, status, created_at),
    CONSTRAINT fk_installation_requests_space FOREIGN KEY (space_id) REFERENCES spaces(id),
    CONSTRAINT chk_installation_request_status CHECK (status IN ('pending', 'accepted', 'rejected'))
);

CREATE TABLE IF NOT EXISTS installations (
    id              VARCHAR(36) PRIMARY KEY,
    request_id      VARCHAR(36) NOT NULL UNIQUE,
    client_id       BIGINT NOT NULL,
    implementer_id  BIGINT NOT NULL,
    space_id        VARCHAR(64) NOT NULL,
    details         TEXT NOT NULL,
    installed_at    DATETIME(6) NOT NULL,
    INDEX idx_installations_implementer_client (implementer_id, client_id, installed_at),
    CONSTRAINT fk_installations_request FOREIGN KEY (request_id) REFERENCES installation_requests(id),
    CONSTRAINT fk_installations_space FOREIGN KEY (space_id) REFERENCES spaces(id)
);
