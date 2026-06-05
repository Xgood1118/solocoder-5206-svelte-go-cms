package services

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/image/draw"
)

const maxImageSize = 1 * 1024 * 1024

func UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image file provided"})
		return
	}
	defer file.Close()

	uploadsDir := "./uploads"
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create uploads directory"})
		return
	}

	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filepath := filepath.Join(uploadsDir, filename)

	tmpFile, err := os.Create(filepath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create file"})
		return
	}
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	fileInfo, _ := tmpFile.Stat()
	if fileInfo.Size() > maxImageSize {
		err = compressImage(filepath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compress image"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"url":  "/uploads/" + filename,
		"path": filepath,
	})
}

func compressImage(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		return err
	}

	quality := 80
	for quality > 20 {
		tmpFile, err := os.Create(filepath + ".tmp")
		if err != nil {
			return err
		}

		switch format {
		case "jpeg":
			err = jpeg.Encode(tmpFile, img, &jpeg.Options{Quality: quality})
		case "png":
			err = png.Encode(tmpFile, img)
		default:
			bounds := img.Bounds()
			newWidth := bounds.Dx() * 3 / 4
			newHeight := bounds.Dy() * 3 / 4
			newImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
			draw.NearestNeighbor.Scale(newImg, newImg.Bounds(), img, bounds, draw.Over, nil)
			err = jpeg.Encode(tmpFile, newImg, &jpeg.Options{Quality: quality})
		}
		tmpFile.Close()

		if err != nil {
			os.Remove(filepath + ".tmp")
			return err
		}

		info, _ := os.Stat(filepath + ".tmp")
		if info.Size() <= maxImageSize {
			os.Rename(filepath+".tmp", filepath)
			return nil
		}
		os.Remove(filepath + ".tmp")
		quality -= 20
	}

	bounds := img.Bounds()
	newWidth := bounds.Dx() / 2
	newHeight := bounds.Dy() / 2
	newImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.NearestNeighbor.Scale(newImg, newImg.Bounds(), img, bounds, draw.Over, nil)

	outFile, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return jpeg.Encode(outFile, newImg, &jpeg.Options{Quality: 60})
}

func StartScheduledTasks() {
	ticker := time.NewTicker(1 * time.Hour)
	go func() {
		for range ticker.C {
			CleanupOldTrash()
			CheckScheduledPublish()
		}
	}()
}
