resource "aws_kms_key" "platform_kms" {
  description             = "KMS key for RDS storage and Secrets Manager encryption"
  deletion_window_in_days = 7
  enable_key_rotation     = true
}

resource "aws_kms_alias" "platform_kms" {
  name          = "alias/${var.project_name}-${var.environment}-kms"
  target_key_id = aws_kms_key.platform_kms.id
}

# Security group strictly permitting PostgreSQL traffic ONLY from EKS worker nodes
resource "aws_security_group" "rds" {
  name        = "${var.project_name}-${var.environment}-rds-sg"
  description = "Allow PostgreSQL inbound exclusively from EKS worker node security group"
  vpc_id      = module.vpc.vpc_id

  ingress {
    description     = "PostgreSQL from EKS nodes"
    protocol        = "tcp"
    from_port       = 5432
    to_port         = 5432
    security_groups = [module.eks.node_security_group_id]
  }

  egress {
    description = "No outbound required"
    protocol    = "-1"
    from_port   = 0
    to_port     = 0
    cidr_blocks = []
  }
}

resource "random_password" "db_password" {
  length  = 24
  special = false
}

resource "aws_db_instance" "postgres" {
  identifier                 = "${var.project_name}-${var.environment}-db"
  allocated_storage          = var.db_settings.allocated_storage
  max_allocated_storage      = var.db_settings.max_allocated_storage
  engine                     = "postgres"
  engine_version             = var.db_settings.engine_version
  instance_class             = var.db_settings.instance_class
  db_name                    = var.db_settings.db_name
  username                   = var.db_settings.db_admin_username
  password                   = random_password.db_password.result
  port                       = 5432
  publicly_accessible        = false
  db_subnet_group_name       = module.vpc.database_subnet_group_name
  vpc_security_group_ids     = [aws_security_group.rds.id]
  storage_encrypted                   = true
  storage_type                        = "gp3"
  kms_key_id                          = aws_kms_key.platform_kms.arn
  iam_database_authentication_enabled = true
  backup_retention_period    = var.db_settings.backup_retention_period
  auto_minor_version_upgrade = true
  deletion_protection        = var.db_settings.deletion_protection
  skip_final_snapshot        = var.db_settings.skip_final_snapshot
  copy_tags_to_snapshot      = true
}

resource "aws_secretsmanager_secret" "db_link" {
  name                    = "${var.project_name}/${var.environment}/db-credentials"
  description             = "Application database URI and credentials"
  kms_key_id              = aws_kms_key.platform_kms.arn
  recovery_window_in_days = 7
}

resource "aws_secretsmanager_secret_version" "db_link" {
  secret_id = aws_secretsmanager_secret.db_link.id
  secret_string = jsonencode({
    DATABASE_URL = "postgresql://${var.db_settings.db_admin_username}:${random_password.db_password.result}@${aws_db_instance.postgres.address}:${aws_db_instance.postgres.port}/${var.db_settings.db_name}"
    DB_HOST      = aws_db_instance.postgres.address
    DB_PORT      = tostring(aws_db_instance.postgres.port)
    DB_NAME      = var.db_settings.db_name
    DB_USERNAME  = var.db_settings.db_admin_username
    DB_PASSWORD  = random_password.db_password.result
  })
}
