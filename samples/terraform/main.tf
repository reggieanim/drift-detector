terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 5.0"
    }
  }
}

provider "aws" {
  region = "us-east-1"
}

resource "aws_instance" "web" {
  ami           = "ami-0123456789abcdef0"
  instance_type = "t3.micro"
  subnet_id     = "subnet-0123456789abcdef0"
  key_name      = "my-key"

  vpc_security_group_ids = [
    "sg-0123456789abcdef0",
    "sg-0fedcba9876543210",
  ]

  tags = {
    Name = "example-web"
    Env  = "dev"
  }
}
