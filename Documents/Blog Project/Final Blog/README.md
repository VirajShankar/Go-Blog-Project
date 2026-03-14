# Blog Platform

A modern, responsive blog platform built with Go and vanilla JavaScript.

## Features

- 🔐 User authentication (signup/signin)
- 📝 Create, read, and delete blog posts
- 🔍 Search functionality
- 📱 Responsive design
- 🎨 Modern UI with smooth animations
- 🌐 Ready for deployment on Vercel

## Tech Stack

- **Backend**: Go with Gin framework
- **Database**: SQLite
- **Frontend**: HTML5, CSS3, JavaScript
- **Deployment**: Vercel

## Local Development

1. Clone the repository
2. Install Go dependencies:
   ```bash
   go mod tidy
   ```
3. Run the application:
   ```bash
   go run main.go
   ```
4. Open your browser and navigate to `http://localhost:8080`

## Deployment on Vercel

1. Install Vercel CLI:
   ```bash
   npm install -g vercel
   ```

2. Login to Vercel:
   ```bash
   vercel login
   ```

3. Deploy:
   ```bash
   vercel --prod
   ```

## Environment Variables

For production deployment, you may need to set:
- `DATABASE_URL` - Database connection string
- `JWT_SECRET` - Secret key for JWT tokens

## API Endpoints

- `POST /api/signup` - User registration
- `POST /api/signin` - User login
- `GET /api/blogs` - Get all blogs
- `POST /api/blogs` - Create new blog
- `GET /api/my-blogs` - Get user's blogs
- `DELETE /api/blogs/:id` - Delete blog
- `GET /api/blogs/search` - Search blogs

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License.
