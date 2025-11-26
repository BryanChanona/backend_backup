package main

import(
	"os"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main(){
	//Cargar variables de entorno
	godotenv.Load()
	serverName := os.Getenv("SERVERNAME")

	r := gin.Default()

	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message":"Servidor: " + serverName})
	})
	r.Run(":8080")

}