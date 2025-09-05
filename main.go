package main

import (
    "log"
    "WedhaWS/go-fiber/injector"
    "WedhaWS/go-fiber/app"

)

func main() {

    UserController := injector.InitializedService()

    app := app.NewRouter(UserController)

    log.Fatal(app.Listen(":3000"))
}