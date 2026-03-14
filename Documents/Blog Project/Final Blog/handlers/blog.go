package handlers

import (
	"blog-api/models"
	"blog-api/services"
	"encoding/json"
	"net/http"
	"strconv"
)

type BlogHandler struct {
	service *services.BlogService
}

func NewBlogHandler() *BlogHandler {
	return &BlogHandler{
		service: services.NewBlogService(),
	}
}

func (h *BlogHandler) CreateBlog(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBlogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("user_id").(uint)

	if err := h.service.CreateBlog(req, userID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Blog created successfully"})
}

func (h *BlogHandler) GetBlogs(w http.ResponseWriter, r *http.Request) {
	blogs, err := h.service.GetBlogs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(blogs)
}

func (h *BlogHandler) GetMyBlogs(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)

	blogs, err := h.service.GetBlogsByUser(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(blogs)
}

func (h *BlogHandler) ListAllBlogs(w http.ResponseWriter, r *http.Request) {
	// For now, just return all blogs (you can implement search later)
	blogs, err := h.service.GetBlogs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(blogs)
}
func (h *BlogHandler) UpdateBlog(w http.ResponseWriter, r *http.Request) {
	blogIDStr := r.URL.Query().Get("id")
	if blogIDStr == "" {
		http.Error(w, "You need to enter a blog id", http.StatusBadRequest)
		return
	}

	blogID, err := strconv.Atoi(blogIDStr)
	if err != nil {
		http.Error(w, "Invalid blog ID format", http.StatusBadRequest)
		return
	}
	
	blog, err := h.service.GetBlogByID(uint(blogID))
	if err != nil {
		http.Error(w, "Blog not found", http.StatusNotFound)
		return
	}
	
	userID := r.Context().Value("user_id").(uint)
	if blog.UserID != userID {
		http.Error(w, "Unauthorized: You can only update your own blogs", http.StatusForbidden)
		return
	}
	
	var req models.CreateBlogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "This is an invalid request body", http.StatusBadRequest)
		return
	}
	
	if err := h.service.UpdateBlog(uint(blogID), req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Blog updated successfully"})
}

func (h *BlogHandler) DeleteBlog(w http.ResponseWriter, r *http.Request) {
	blogIDStr := r.URL.Query().Get("id")
	if blogIDStr == "" {
		http.Error(w, "Missing blog ID", http.StatusBadRequest)
		return
	}

	blogID, err := strconv.Atoi(blogIDStr)
	if err != nil {
		http.Error(w, "Invalid blog ID format", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("user_id").(uint)
	
	// Check if the blog belongs to the user
	blog, err := h.service.GetBlogByID(uint(blogID))
	if err != nil {
		http.Error(w, "Blog not found", http.StatusNotFound)
		return
	}
	
	if blog.UserID != userID {
		http.Error(w, "Unauthorized: You can only delete your own blogs", http.StatusForbidden)
		return
	}

	if err := h.service.DeleteBlog(uint(blogID)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Blog deleted successfully"})
}
