BISMILLAH
=========
go mod init github.com/muhammadirfanmubasyir-sys/golang-jwt-auth        
go: creating new go.mod: module github.com/muhammadirfanmubasyir-sys/golang-jwt-auth
======================================
go get -u github.com/gin-gonic/gin

go get -u gorm.io/gorm

go get -u gorm.io/driver/postgres

go get -u golang.org/x/crypto/bcrypt

go get -u github.com/golang-jwt/jwt/v5

go get github.com/joho/godotenv
-------------------------------------------------------------------------------------------
go install github.com/githubnemo/CompileDaemon@latest
D:\PROJECTS\golang\projects\golang-jwt-auth>compiledaemon --command="./golang-jwt-auth"

2026/05/06 11:05:29 Running build command!
2026/05/06 11:05:42 Build ok.
2026/05/06 11:05:42 Restarting the given command.
2026/05/06 11:05:42 stderr: Hello, World!
-------------------------------------------------------------------------------------------
POST: localhost:3000/sign-up
Request Body Json:
{
  "name": "aisyah",
  "email": "aisyah@gmail.com",
  "password": "abc123"
}
Response:
{
    "message": "User created successfully",
    "user": {
        "ID": 6,
        "CreatedAt": "2026-05-06T15:14:33.0887523+07:00",
        "UpdatedAt": "2026-05-06T15:14:33.0887523+07:00",
        "DeletedAt": null,
        "Name": "aisyah",
        "Email": "aisyah@gmail.com",
        "Password": "$2a$14$dVlWRiVGhELglt3U.OSb7eUyh7YANrjxzQdYOurcC08dtJM9yIPg."
    }
}
-----------------------------------------------------------------------------------
POST: localhost:3000/login
Request Body Json:
{
  "email": "aisyah@gmail.com",
  "password": "abc123"
}
Response:
{
    "message": "Login successful",
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzgxNDE2OTYsInN1YiI6Nn0.Iac_KxqoEbAH8CAM_rPFuHmaye_Emp0v-RE7s_LRUy0"
}
------------------------------------------------------------------------------------------------------------------------------------
GET: localhost:3000/validate
REQUEST HEADER: 
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzgxNDE2OTYsInN1YiI6Nn0.Iac_KxqoEbAH8CAM_rPFuHmaye_Emp0v-RE7s_LRUy0

RESPONSE:
{
    "message": "aisyah is authenticated"
}
-----------------------------------------------
server.log
==========
IN REQUIRE AUTH MIDDLEWARE...
USER FOUND:  {{6 2026-05-06 15:14:33.088752 +0700 +07 2026-05-06 15:14:33.088752 +0700 +07 {0001-01-01 00:00:00 +0000 UTC false}} aisyah aisyah@gmail.com $2a$14$dVlWRiVGhELglt3U.OSb7eUyh7YANrjxzQdYOurcC08dtJM9yIPg.}
USER ID FROM TOKEN:  6
IN VALIDATE CONTROLLER...
USER FROM CONTEXT:  {{6 2026-05-06 15:14:33.088752 +0700 +07 2026-05-06 15:14:33.088752 +0700 +07 {0001-01-01 00:00:00 +0000 UTC false}} aisyah aisyah@gmail.com $2a$14$dVlWRiVGhELglt3U.OSb7eUyh7YANrjxzQdYOurcC08dtJM9yIPg.}