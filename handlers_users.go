package main

import (
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserRow struct {
	ID       int
	Username string
	Role     string
}
type UsersPage struct {
	User    Session
	Users   []UserRow
	Message string
	Success bool
}

func usersHandler(w http.ResponseWriter, r *http.Request, s Session) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	page := UsersPage{User: s}
	if r.Method == http.MethodPost {
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		role := r.FormValue("role")
		switch {
		case username == "" || len(username) > 50:
			page.Message = "Username is required (maximum 50 characters)."
		case len(password) < 6:
			page.Message = "Password must be at least 6 characters."
		case len(password) > 72:
			page.Message = "Password must be 72 bytes or fewer."
		case role != "admin" && role != "staff":
			page.Message = "Invalid role."
		default:
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				page.Message = "Could not hash the password."
			} else {
				_, err = db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
					username, string(hash), role)
				switch {
				case err == nil:
					page.Message, page.Success = "User added successfully.", true
				case mysqlErrNo(err) == 1062:
					page.Message = "Username is already taken."
				default:
					log.Println(err)
					page.Message = "Could not add the user."
				}
			}
		}
	}
	rows, err := db.Query("SELECT id, username, role FROM users ORDER BY id")
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	page.Users = []UserRow{}
	for rows.Next() {
		var u UserRow
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			log.Println(err)
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		page.Users = append(page.Users, u)
	}
	_ = tpl.ExecuteTemplate(w, "users.html", page)
}
