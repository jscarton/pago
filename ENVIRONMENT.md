# Environment Configuration

Pago supports configuration through environment variables, making it easy to deploy in different environments without code changes.

## Quick Start

1. Copy the example environment file:
   ```bash
   cp env.example .env
   ```

2. Update the values in `.env` for your environment:
   ```bash
   # Database Configuration
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_password
   DB_NAME=your_database
   DB_SSLMODE=disable

   # Server Configuration
   PORT=8080
   ```

3. Run Pago:
   ```bash
   go run cmd/example/main.go
   ```

## Environment Variables

### Required Variables

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` | `localhost`, `db.example.com` |
| `DB_PORT` | PostgreSQL port | `5432` | `5432`, `5433` |
| `DB_USER` | Database username | `postgres` | `postgres`, `myuser` |
| `DB_PASSWORD` | Database password | `password` | `secret123` |
| `DB_NAME` | Database name | `postgres` | `mydb`, `production` |
| `DB_SSLMODE` | SSL connection mode | `disable` | `disable`, `require`, `verify-full` |

### Optional Variables

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `PORT` | Server port | `8080` | `8080`, `3000`, `80` |
| `HOST` | Server host | `0.0.0.0` | `0.0.0.0`, `localhost` |

## Database SSL Modes

| Mode | Description | Use Case |
|------|-------------|----------|
| `disable` | No SSL | Development, trusted networks |
| `require` | SSL required | Production with self-signed certificates |
| `verify-ca` | SSL with CA verification | Production with proper certificates |
| `verify-full` | SSL with full verification | Production with hostname verification |

## Example Configurations

### Development
```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=dev_db
DB_SSLMODE=disable
PORT=8080
```

### Production
```bash
DB_HOST=prod-db.example.com
DB_PORT=5432
DB_USER=app_user
DB_PASSWORD=secure_password_123
DB_NAME=production_db
DB_SSLMODE=verify-full
PORT=80
```

### Docker
```bash
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=app_db
DB_SSLMODE=disable
PORT=8080
```

## Loading Environment Variables

### Method 1: Using .env file (Recommended)
Create a `.env` file in your project root:
```bash
# .env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=mydb
DB_SSLMODE=disable
PORT=8080
```

### Method 2: Export variables
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=password
export DB_NAME=mydb
export DB_SSLMODE=disable
export PORT=8080
```

### Method 3: Set in shell session
```bash
DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=password DB_NAME=mydb DB_SSLMODE=disable PORT=8080 go run cmd/example/main.go
```

## Docker Environment

When using Docker, you can pass environment variables:

```bash
docker run -e DB_HOST=host.docker.internal \
           -e DB_PORT=5432 \
           -e DB_USER=postgres \
           -e DB_PASSWORD=password \
           -e DB_NAME=mydb \
           -e DB_SSLMODE=disable \
           -e PORT=8080 \
           -p 8080:8080 \
           pago
```

Or use an environment file:
```bash
docker run --env-file .env -p 8080:8080 pago
```

## Docker Compose

```yaml
version: '3.8'
services:
  pago:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=postgres
      - DB_PASSWORD=password
      - DB_NAME=mydb
      - DB_SSLMODE=disable
      - PORT=8080
    depends_on:
      - postgres

  postgres:
    image: postgres:15
    environment:
      - POSTGRES_DB=mydb
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=password
    ports:
      - "5432:5432"
```

## Security Best Practices

1. **Never commit `.env` files** - Add `.env` to your `.gitignore`
2. **Use strong passwords** - Generate secure passwords for production
3. **Use SSL in production** - Set `DB_SSLMODE=verify-full` for production
4. **Limit database permissions** - Create dedicated users with minimal required permissions
5. **Use secrets management** - Consider using tools like HashiCorp Vault or AWS Secrets Manager

## Troubleshooting

### Connection Issues
- Verify database is running: `pg_isready -h localhost -p 5432`
- Check firewall settings
- Verify credentials and database name
- Check SSL mode compatibility

### Port Issues
- Ensure port is not in use: `lsof -i :8080`
- Check if port is accessible from outside (for Docker)
- Verify firewall rules

### SSL Issues
- For development, use `DB_SSLMODE=disable`
- For production, ensure certificates are properly configured
- Check certificate validity and hostname matching
