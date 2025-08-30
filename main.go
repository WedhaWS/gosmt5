package main

import (
    "log"
    "ArthaFreestyle/go-fiber/injector"
    "ArthaFreestyle/go-fiber/app"

)

func main() {

    UserController := injector.InitializedService()

    app := app.NewRouter(UserController)

    log.Fatal(app.Listen(":3000"))
}