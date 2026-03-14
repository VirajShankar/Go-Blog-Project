package services

import (
	"blog-api/database"
	"blog-api/models"
)

type BlogService struct{}

func NewBlogService() *BlogService {
	return &BlogService{}
}

func (s *BlogService) CreateBlog(req models.CreateBlogRequest, userID uint) error {
	blog := models.Blog{
		Title:       req.Title,
		Description: req.Description,
		UserID:      userID,
	}

	return database.DB.Create(&blog).Error
}

func (s *BlogService) GetBlogs() ([]models.Blog, error) {
	var blogs []models.Blog
	err := database.DB.Preload("User").Find(&blogs).Error
	return blogs, err
}

func (s *BlogService) GetBlogsByUser(userID uint) ([]models.Blog, error) {
	var blogs []models.Blog
	err := database.DB.Where("user_id = ?", userID).Find(&blogs).Error
	return blogs, err
}

func (s *BlogService) GetBlogByID(blogID uint) (*models.Blog, error) {
	var blog models.Blog
	err := database.DB.Where("id = ?", blogID).First(&blog).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (s *BlogService) UpdateBlog(blogID uint, req models.CreateBlogRequest) error {
	return database.DB.Model(&models.Blog{}).Where("id = ?", blogID).
		Updates(map[string]interface{}{
			"title":       req.Title,
			"description": req.Description,
		}).Error
}

func (s *BlogService) DeleteBlog(blogID uint) error {
	return database.DB.Delete(&models.Blog{}, blogID).Error
}
