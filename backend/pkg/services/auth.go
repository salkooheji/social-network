package services

import (
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
)

func RegisterUser(user *models.User) error {
    // Validate input
    if strings.TrimSpace(user.Email) == "" || strings.TrimSpace(user.Password) == "" {
        return errors.New("email and password are required")
    }

     // Field length validations
    if len(user.FirstName) > 50 {
        return errors.New("first name must be 50 characters or less")
    }
    if len(user.LastName) > 50 {
        return errors.New("last name must be 50 characters or less")
    }
    if len(user.Email) > 254 {
        return errors.New("email must be 254 characters or less")
    }
    if len(user.Password) < 6 || len(user.Password) > 72 {
        return errors.New("password must be between 6 and 72 characters")
    }
    if len(user.AboutMe) > 100 {
        return errors.New("about me must be 100 characters or less")
    }


    // Email format validation
    emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
    if !emailRegex.MatchString(user.Email) {
        return errors.New("invalid email format")
    }

    // Check if user exists
    var count int
    err := db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", user.Email).Scan(&count)
    if err != nil {
        return err
    }
    if count > 0 {
        return errors.New("email already registered")
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }

    // Create user
    _, err = db.DB.Exec(`
        INSERT INTO users 
        (email, password, first_name, last_name, dob, avatar, nickname, about_me, is_public)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
        user.Email,
        string(hashedPassword),
        user.FirstName,
        user.LastName,
        user.Dob,
        user.Avatar,
        user.Nickname,
        user.AboutMe,
        user.IsPublic,
    )
    return err
}

func Login(email, password string) (*models.User, error) {
    // Find user
    var user models.User
    err := db.DB.QueryRow(`
        SELECT id, email, password, first_name, last_name, avatar, is_public 
        FROM users WHERE email = ?`, email).
        Scan(&user.ID, &user.Email, &user.Password, &user.FirstName, &user.LastName, &user.Avatar, &user.IsPublic)
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, errors.New("invalid credentials")
        }
        return nil, err
    }

    // Compare password
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        return nil, errors.New("invalid credentials")
    }

    // Clear password before returning
    user.Password = ""
    return &user, nil
}

func GetUserByID(userID int) (*models.User, error) {
    var user models.User
    err := db.DB.QueryRow(`
        SELECT 
            u.id,
            u.email,
            u.first_name,
            u.last_name,
            u.dob,
            u.avatar,
            u.nickname,
            u.about_me,
            u.is_public,
            u.created_at,
            (SELECT COUNT(*) FROM followers WHERE user_id = u.id AND status = 'accepted') AS followers,
            (SELECT COUNT(*) FROM followers WHERE follower_id = u.id AND status = 'accepted') AS following,
            (SELECT COUNT(*) FROM posts WHERE user_id = u.id) AS posts_count
        FROM users u
        WHERE u.id = ?`, userID).Scan(
            &user.ID,
            &user.Email,
            &user.FirstName,
            &user.LastName,
            &user.Dob,
            &user.Avatar,
            &user.Nickname,
            &user.AboutMe,
            &user.IsPublic,
            &user.CreatedAt,
            &user.Followers,
            &user.Following,
            &user.PostsCount,
        )
    
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func SetCurrentToken(userID int, token string) error {
	if token == "" {
		_, err := db.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
		return err
	}
	// Insert session row with default expiry 7 days
	expires := time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339)
	_, err := db.DB.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`, token, userID, expires)
	return err
}

func GetCurrentToken(userID int) (string, error) {
	var token string
	err := db.DB.QueryRow(`SELECT token FROM sessions WHERE user_id = ? ORDER BY created_at DESC LIMIT 1`, userID).Scan(&token)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return token, nil
}