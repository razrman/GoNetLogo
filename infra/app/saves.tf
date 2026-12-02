# Saved models. Private, versioned, encrypted. The task role can touch
# only keys under users/. A person's prefix is enforced by the server;
# the task is shared, so IAM cannot separate one visitor from another.
# force_destroy is off: Infra down stops while objects remain, which
# keeps saved models when the rest of the app stack is removed.

resource "aws_s3_bucket" "saves" {
  bucket        = "gonetlogo-saves-${var.account_id}"
  force_destroy = false
}

resource "aws_s3_bucket_public_access_block" "saves" {
  bucket = aws_s3_bucket.saves.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_ownership_controls" "saves" {
  bucket = aws_s3_bucket.saves.id

  rule {
    object_ownership = "BucketOwnerEnforced"
  }
}

resource "aws_s3_bucket_versioning" "saves" {
  bucket = aws_s3_bucket.saves.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "saves" {
  bucket = aws_s3_bucket.saves.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

data "aws_iam_policy_document" "task_saves" {
  statement {
    sid       = "ListOwnPrefix"
    effect    = "Allow"
    actions   = ["s3:ListBucket"]
    resources = [aws_s3_bucket.saves.arn]

    condition {
      test     = "StringLike"
      variable = "s3:prefix"
      values   = ["users/*"]
    }
  }

  statement {
    sid    = "ObjectReadWrite"
    effect = "Allow"
    actions = [
      "s3:GetObject",
      "s3:PutObject",
      "s3:DeleteObject",
    ]
    resources = ["${aws_s3_bucket.saves.arn}/users/*"]
  }
}

resource "aws_iam_role" "task" {
  name               = "gonetlogo-ecs-task"
  description        = "GoNetLogo task role for per-user saved models."
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_assume.json
}

resource "aws_iam_role_policy" "task_saves" {
  name   = "gonetlogo-saves"
  role   = aws_iam_role.task.id
  policy = data.aws_iam_policy_document.task_saves.json
}
