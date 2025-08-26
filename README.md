# Micro-Influencer Campaign Manager

A comprehensive SaaS platform for managing micro-influencer campaigns in India's D2C market. Built specifically for marketing managers who need to organize and streamline their influencer marketing operations.

## 🎯 Overview

This platform solves the operational chaos that comes with managing multiple micro-influencers. Instead of relying on spreadsheets and manual processes, it provides a clean, organized dashboard that digitizes the entire workflow from campaign creation to payment processing.

## 🚀 Key Features

### Campaign Management
- **Create Campaigns**: Set up campaigns with detailed briefs, deliverables, and key messages
- **Campaign Tracking**: Monitor campaign status (draft, active, paused, completed)
- **Budget Management**: Track campaign budgets and currency (default: INR)

### Influencer Management
- **Bulk Import**: Import multiple influencers via CSV or API
- **Influencer Onboarding**: Streamlined onboarding process with address collection
- **Status Tracking**: Kanban-style workflow tracking:
  - Invited → Onboarded → Product Sent → Content Draft Submitted → Approved → Content Live → Payment Ready → Payment Completed

### Content & Payment Tracking
- **Content Approval**: Review and approve influencer content
- **Performance Metrics**: Track likes, comments, and engagement
- **Payment Processing**: Manage UPI payments with status tracking
- **Product Tracking**: Monitor product shipment and delivery

## 👥 Target Users

**Primary User: Priya, Marketing Manager**
- Works at a Bengaluru-based D2C organic skincare brand
- Manages 40+ micro-influencers simultaneously
- Currently uses spreadsheets for tracking
- Needs automated workflows and payment processing

### Pain Points Solved
- ❌ Spreadsheet chaos and accidental data loss
- ❌ Manual follow-up messages
- ❌ Address collection via emails/DMs
- ❌ Manual UPI payment processing
- ✅ Organized campaign management
- ✅ Automated status tracking
- ✅ Centralized influencer portal
- ✅ Bulk payment processing

## 🛠 Technology Stack

- **Backend**: Go 1.24 with Gin framework
- **Database**: PostgreSQL with Ent ORM
- **Authentication**: JWT-based session management
- **Queue System**: Asynq for background jobs
- **Caching**: Redis for session storage
- **Dependency Injection**: Wire for clean architecture
- **API Documentation**: RESTful API design

## 🏗 Architecture

### Action-Based Design
- **No Services**: Pure action-based architecture
- **Clean Separation**: DTOs, Actions, Registries, Routes
- **Dependency Injection**: Wire-managed dependencies
- **Middleware**: Authentication, CORS, Rate limiting

### Database Schema
- **Organizations**: Multi-tenant support
- **Campaigns**: Campaign management with status tracking
- **Influencers**: Complete influencer profiles and workflow states
- **Users**: Role-based access (user, admin, campaign_manager, brand_manager)

## 🚀 Quick Start

### Prerequisites
- Go 1.24+
- PostgreSQL
- Redis

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd micro-influencer-manager
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment**
   ```bash
   cp .env.example .env
   # Edit .env with your database and Redis credentials
   ```

4. **Run database migrations**
   ```bash
   go run cmd/migrate/main.go
   ```

5. **Start the server**
   ```bash
   go run cmd/server/main.go
   ```

### Docker Setup

```bash
# Development
docker-compose -f docker/docker-compose.dev.yml up

# Production
docker-compose -f docker/docker-compose.prod.yml up
```

## 📡 API Endpoints

### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/logout` - User logout

### Campaigns
- `POST /api/v1/campaigns` - Create campaign
- `GET /api/v1/campaigns` - List campaigns (with pagination)

### Influencers
- `POST /api/v1/influencers` - Create influencer
- `POST /api/v1/influencers/bulk-import` - Bulk import influencers

### Users
- `GET /api/v1/users/me` - Get current user
- `GET /api/v1/users/:id` - Get user by ID

## 🔧 Development

### Project Structure
```
├── cmd/                    # Application entry points
│   ├── server/            # Main API server
│   ├── worker/            # Background job worker
│   └── migrate/           # Database migration tool
├── ent/                   # Database schema and generated code
├── internal/              # Internal application code
│   ├── auth/             # Authentication module
│   ├── campaign/         # Campaign management
│   ├── influencer/       # Influencer management
│   ├── user/             # User management
│   ├── shared/           # Shared utilities and middleware
│   └── di/               # Dependency injection
├── pkg/                   # Public packages
│   ├── database/         # Database utilities
│   ├── redis/            # Redis utilities
│   └── queue/            # Queue utilities
└── docker/               # Docker configurations
```

### Code Generation

```bash
# Generate Ent code
cd ent && go generate

# Generate Wire dependencies
cd internal/di && go generate
```

### Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...
```

## 📊 Database Schema

### Core Entities

**Organizations**
- Multi-tenant support
- Industry and size classification
- Active/inactive status management

**Campaigns**
- Campaign details and briefs
- Deliverables and key messages
- Budget and timeline tracking
- Status workflow management

**Influencers**
- Complete profile information
- Campaign association
- Workflow status tracking
- Payment and content management

**Users**
- Role-based access control
- Organization association
- Session management

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

For support and questions, please open an issue in the repository or contact the development team.

---

**Built for India's D2C Market** 🚀
