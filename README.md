# AppDirect India AI Workshop Registration SPA

A production-ready React Single Page Application for event registration with a Go backend and Firestore database.

## Features

- **Hero Section** with call-to-action buttons
- **Sessions & Speakers** grid display
- **Registration Form** with live attendee count
- **Location** section with Google Maps integration
- **Admin Panel** with password protection:
  - Attendee list and details
  - Speaker CRUD operations
  - Session CRUD operations
  - Analytics pie chart (attendee breakdown by designation)

## Tech Stack

### Frontend
- React 18 with TypeScript
- Vite for build tooling
- Tailwind CSS for styling
- React Router for navigation
- Recharts for data visualization

### Backend
- Go 1.21+
- Gin web framework
- Firebase Admin SDK for Firestore
- Gorilla Sessions for authentication

### Database
- Google Cloud Firestore

## Prerequisites

- Node.js 18+ and npm
- Go 1.21+
- Firebase project with Firestore enabled
- Firebase service account JSON file

## Setup Instructions

### 1. Clone the Repository

```bash
git clone <repository-url>
cd dops-demo-3
```

### 2. Firebase Setup

1. Create a Firebase project at [Firebase Console](https://console.firebase.google.com/)
2. Enable Firestore Database
3. Go to Project Settings > Service Accounts
4. Generate a new private key and download the JSON file
5. Save the JSON file as `serviceAccount.json` in the project root

### 3. Backend Setup

1. Navigate to the backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Create a `.env` file in the project root (copy from `.env.example`):
```bash
cp ../.env.example ../.env
```

4. Edit `.env` and set the following variables:
```env
PORT=8080
FIRESTORE_SUBSET_ID=workshop-2024
FIREBASE_SERVICE_ACCOUNT_PATH=./serviceAccount.json
ADMIN_PASSWORD=your-secure-password-here
SESSION_SECRET=your-random-session-secret-here
CORS_ORIGIN=http://localhost:5173
```

5. Run the backend server:
```bash
go run main.go
```

The backend will start on `http://localhost:8080`

### 4. Frontend Setup

1. Navigate to the frontend directory (in a new terminal):
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Create a `.env` file:
```bash
echo "VITE_API_URL=http://localhost:8080" > .env
```

4. Start the development server:
```bash
npm run dev
```

The frontend will start on `http://localhost:5173`

### 5. Access the Application

- **Public Site**: Open `http://localhost:5173` in your browser
- **Admin Panel**: Click "Admin Login" in the footer and enter the password set in `ADMIN_PASSWORD`

## Project Structure

```
dops-demo-3/
├── backend/
│   ├── handlers/      # API route handlers
│   ├── models/        # Data models
│   ├── db/            # Firestore connection
│   ├── middleware/    # Auth middleware
│   └── main.go        # Entry point
├── frontend/
│   ├── src/
│   │   ├── components/  # React components
│   │   ├── services/   # API service layer
│   │   └── App.tsx     # Main app component
│   └── package.json
├── .env.example        # Environment variables template
├── .gitignore
└── README.md
```

## API Endpoints

### Public Endpoints

- `GET /api/sessions` - List all sessions with speakers
- `GET /api/speakers` - List all speakers
- `GET /api/attendees/count` - Get total attendee count
- `POST /api/register` - Register a new attendee

### Admin Endpoints (Protected)

- `POST /api/admin/login` - Admin login
- `POST /api/admin/logout` - Admin logout
- `GET /api/admin/attendees` - List all attendees
- `GET /api/admin/attendees/:id` - Get attendee details
- `GET /api/admin/attendees/stats` - Get designation breakdown
- `GET /api/admin/speakers` - List speakers
- `POST /api/admin/speakers` - Create speaker
- `PUT /api/admin/speakers/:id` - Update speaker
- `DELETE /api/admin/speakers/:id` - Delete speaker
- `GET /api/admin/sessions` - List sessions
- `POST /api/admin/sessions` - Create session
- `PUT /api/admin/sessions/:id` - Update session
- `DELETE /api/admin/sessions/:id` - Delete session

## Environment Variables

### Backend (.env)

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `FIRESTORE_SUBSET_ID` | Firestore subcollection identifier | Required |
| `FIREBASE_SERVICE_ACCOUNT_PATH` | Path to Firebase service account JSON | Required |
| `ADMIN_PASSWORD` | Password for admin login | Required |
| `SESSION_SECRET` | Secret for session cookies | Required |
| `CORS_ORIGIN` | Frontend URL for CORS | `http://localhost:5173` |

### Frontend (.env)

| Variable | Description | Default |
|----------|-------------|---------|
| `VITE_API_URL` | Backend API URL | `http://localhost:8080` |

## Security Notes

- Never commit `.env` files or `serviceAccount.json` to version control
- Use strong passwords for `ADMIN_PASSWORD` and `SESSION_SECRET` in production
- Enable HTTPS in production and set `Secure: true` in session options
- Consider implementing rate limiting for production use

## Development

### Backend

```bash
cd backend
go run main.go
```

### Frontend

```bash
cd frontend
npm run dev
```

### Building for Production

**Frontend:**
```bash
cd frontend
npm run build
```

**Backend:**
```bash
cd backend
go build -o bin/server main.go
```

## Firestore Database Structure

The application uses subcollections under a parent document in the `workshops` collection:

- `workshops/{SUBSET_ID}/attendees` - Attendee registrations
- `workshops/{SUBSET_ID}/speakers` - Speaker profiles
- `workshops/{SUBSET_ID}/sessions` - Workshop sessions

Where `{SUBSET_ID}` is the value of the `FIRESTORE_SUBSET_ID` environment variable.

## Troubleshooting

### Backend won't start
- Ensure Firebase service account JSON file exists and path is correct
- Check that all environment variables are set
- Verify Firestore is enabled in your Firebase project

### Frontend can't connect to backend
- Ensure backend is running on the correct port
- Check `VITE_API_URL` in frontend `.env`
- Verify CORS settings in backend

### Admin login fails
- Verify `ADMIN_PASSWORD` is set correctly in backend `.env`
- Check browser console for errors
- Ensure cookies are enabled in your browser

## License

This project is for demonstration purposes.

