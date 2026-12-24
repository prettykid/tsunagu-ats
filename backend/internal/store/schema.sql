CREATE TABLE IF NOT EXISTS jobs (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id BIGINT UNSIGNED NOT NULL,
  title VARCHAR(100) NOT NULL,
  description TEXT NOT NULL,
  status ENUM('open','closed') NOT NULL DEFAULT 'open',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_jobs_tenant (tenant_id, deleted_at)
);

CREATE TABLE IF NOT EXISTS job_requirements (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id BIGINT UNSIGNED NOT NULL,
  job_id BIGINT UNSIGNED NOT NULL,
  kind ENUM('must','want') NOT NULL,
  text VARCHAR(200) NOT NULL,
  sort_order INT NOT NULL,
  KEY idx_requirements_job (tenant_id, job_id),
  FOREIGN KEY (job_id) REFERENCES jobs (id)
);

CREATE TABLE IF NOT EXISTS candidates (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(100) NOT NULL,
  summary TEXT NOT NULL,
  confirmed_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_candidates_tenant (tenant_id)
);

CREATE TABLE IF NOT EXISTS candidate_experiences (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id BIGINT UNSIGNED NOT NULL,
  candidate_id BIGINT UNSIGNED NOT NULL,
  company VARCHAR(100) NOT NULL,
  role VARCHAR(100) NOT NULL,
  start_ym CHAR(7) NULL,
  end_ym CHAR(7) NULL COMMENT 'NULLは在職中',
  description TEXT NOT NULL,
  sort_order INT NOT NULL,
  KEY idx_experiences_candidate (tenant_id, candidate_id),
  FOREIGN KEY (candidate_id) REFERENCES candidates (id)
);

CREATE TABLE IF NOT EXISTS candidate_skills (
  tenant_id BIGINT UNSIGNED NOT NULL,
  candidate_id BIGINT UNSIGNED NOT NULL,
  skill_name VARCHAR(50) NOT NULL,
  PRIMARY KEY (candidate_id, skill_name),
  FOREIGN KEY (candidate_id) REFERENCES candidates (id)
);

CREATE TABLE IF NOT EXISTS applications (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id BIGINT UNSIGNED NOT NULL,
  candidate_id BIGINT UNSIGNED NOT NULL,
  job_id BIGINT UNSIGNED NOT NULL,
  status ENUM('screening','first_interview','final_interview','offer','pooled','rejected') NOT NULL DEFAULT 'screening',
  source ENUM('media','agent','referral','rediscovery') NOT NULL,
  reason VARCHAR(500) NOT NULL DEFAULT '',
  decided_on DATE NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_applications (candidate_id, job_id),
  KEY idx_applications_job (tenant_id, job_id, status),
  FOREIGN KEY (candidate_id) REFERENCES candidates (id),
  FOREIGN KEY (job_id) REFERENCES jobs (id)
);

CREATE TABLE IF NOT EXISTS match_results (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id BIGINT UNSIGNED NOT NULL,
  candidate_id BIGINT UNSIGNED NOT NULL,
  job_id BIGINT UNSIGNED NOT NULL,
  model VARCHAR(100) NOT NULL,
  prompt_version VARCHAR(50) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_match_results (candidate_id, job_id),
  KEY idx_match_results_job (tenant_id, job_id),
  FOREIGN KEY (candidate_id) REFERENCES candidates (id),
  FOREIGN KEY (job_id) REFERENCES jobs (id)
);

CREATE TABLE IF NOT EXISTS match_items (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id BIGINT UNSIGNED NOT NULL,
  match_result_id BIGINT UNSIGNED NOT NULL,
  requirement_id BIGINT UNSIGNED NOT NULL,
  verdict ENUM('met','unmet','unknown') NOT NULL,
  evidence VARCHAR(500) NOT NULL DEFAULT '',
  UNIQUE KEY uq_match_items (match_result_id, requirement_id),
  FOREIGN KEY (match_result_id) REFERENCES match_results (id),
  FOREIGN KEY (requirement_id) REFERENCES job_requirements (id)
);
