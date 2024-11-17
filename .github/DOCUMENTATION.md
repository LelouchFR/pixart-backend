# Code Documentation

## Table of Content

- [Api](#api)
    - [routes](#routes)
- [Manager](#manager)
    - [pixel](#pixel)
    - [user](#user)
- [Utils](#utils)
    - [env](#env)
    - [time](#time)
- [Websocket](#websocket)
    - [client](#client)
    - [events](#events)
    - [manager](#manager)
    - [otp](#otp)
- [Tables](#tables)
    - [Colors](#colors)
    - [Departments](#departments)

### Api

#### routes

the function needs to be run in the `cmd/server/main.go` file.

```go
func SetupRoutes(db *sql.DB)
```

the possible routes are:

|  Route   |   Description   |
|----------|-----------------|
| `/login` | login to websocket using username and password |
|  `/ws`   | websocket connection and manager. note: you need the `?otp` parameter to connect, else you will not be able to connect to the websocket |

### Manager

#### pixel

The pixel structure looks like this:

|   Go Value  |   Type   |  Json Value  | Description |
|-------------|----------|--------------|-------------|
|    `X`      |  `int`   |     `x`      | x axis value |
|    `Y`      |  `int`   |     `y`      | y axis value |
|  `Color`    |  `int`   |   `color`    | see [color table](#colors) |
|  `UserID`   |  `int`   |  `user_id`   | user id to find back who placed the pixel |
| `CreatedAt` | `string` | `created_at` | creation time to calculate when can the next pixel be placed by the user |

to create a pixel into memory, you have to use the factory:

```go
func NewPixel(x int, y int, color int, uid int, created_at string) *Pixel
```

example:

```go
pixel := NewPixel(100, 100, 0, 1, time.Now())
```

after having created the pixel, you should add it into the mysql database using the method that asks an entry to a `db`.

```go
func (px *Pixel) CreatePixel(db *sql.DB) error
```

example:
 
```go

pixel := NewPixel(100, 100, 0, 1 time.Now())

err := pixel.CreatePixel(db)
if err != nil {
    return err
}
```

to update a pixel, you have to create a new instance of a pixel, with the changed values of the one pixel you want to update.

```go
func (px *Pixel) UpdatePixel(db *sql.DB) error
```

example:

```go
pixel := NewPixel(100, 100, 5, 1, time.Now())

err := pixel.UpdatePixel(db)
if err != nil {
    return err
}
```

To get a specific pixel

```go
func GetPixel(db *sql.DB, x int, y int) (*Pixel, error)
```

example:

```go
pixel, err := GetPixel(db, 100, 100)
if err != nil {
    return err
}
```

To create the canvas, there's no factory for it, but can be directly written to database to not overflow memory of the sever, by using the function, it will not delete created pixels by people, but will add pixels where there is none, so it's easier to scale the canvas without destroying existing work.

```go
func CreateCanvas(db *sql.DB, width int, height int) error
```

example:

```go
err = CreateCanvas(db, 100, 100) // does not delete existing placed pixels
if err != nil {
    log.Fatal(err)
}
```

You can also get the canvas and add it at this moment in a variable, instead of creating an instance of a canvas, the value returned is an array of `*Pixel`.

```go
func GetCanvas(db *sql.DB, width int, height int) ([]*Pixel, error)
```

example:

```go
canvas, err := GetCanvas(db, 10, 10)
if err != nil {
    return err
}
```

#### user

The value of an instance of a user, is:

|   Go Value    |   Type   |   Json Value   | Description |
|---------------|----------|----------------|-------------|
|     `Id`      |  `int`   |      `id`      | id of the user |
|  `Username`   | `string` |   `username`   | x |
|  `Password`   | `string` |   `password`   | password of the user (encrypted using a rsa key) |
| `Department`  |  `int`   |  `department`  | see [department table](#department) |
| `TilesPlaced` |  `int`   | `tiles_placed` | number of tiles placed by the user |

To create a user, you have to first create an instance of the `*User` struct using the factory

```go
func NewUser(id int, username string, password string, department int) *User
```

example:

```go
user_1 := NewUser(1, "User1", "Password", 0)
```

Then to put him into the database, you have to take the instance you just created to push it to MySQL:

```go
func (usr *User) CreateUser(db *sql.DB) error
```

example:

```go
err := user_1.CreateUser(db)
if err != nil {
    return err
}
```

Same process than creating a user into the database, but for deleting a user from the database.

```go
func (usr *User) DeleteUser(db *sql.DB) error
```

example:

```go
err := user_1.DeleteUser(db)
if err != nil {
    return err
}
```

To update a user, you have to create an instance of the user you want to change, then update the informations about this instance to push it then to database.

```go
func (usr *User) updateUser(db *sql.DB, id int, username string, department int) error
```

example:

```go
user_2 := NewUser(2, "User2", "Password", 2)
err := user_2.CreateUser(db)
if err != nil {
    return err
}

err = user_2.updateUser(2, "user_2", 1)
if err != nil {
    return err
}
```

Use an other function to update the number of tiles the user has placed:

```go
func (usr *User) updateUserTilesPlaced(db *sql.DB) error
```

example:

```go
err := user_2.updateUserTilesPlaced(db)
if err != nil {
    return err
}
```

To get the user from the database, you can do it using the `username` (`string`) or the `user_id` (`int`).

```go
func GetUser(db *sql.DB, username string) (*User, error)
// or
func GetUserWithUID(db *sql.DB, user_id int) (*User, error)
```

example:

```go
user_1, err := GetUser(db, "User1")
if err != nil {
    return nil
}

user_2, err := GetUserWithUID(db, 2)
if err != nil {
    return nil
}
```

### Utils

#### env

> [!WARNING]
> To get environment variable, make sure that the `.env` file is in the `.gitignore` file to not leak your personal informations.
>
> to add environment variables to the code, use this function:

```go
func NewEnvFile(file string) *EnvFile
```

to add an environment variable, you have to import the `.env`:

```go
env := NewEnvFile(".env")
```

the structure of the environment file is:

|       Go Value       |   Type   |
|----------------------|----------|
|     `MySQL.User`     | `string` |
|   `MySQL.Password`   | `string` |
|   `MySQL.Database`   | `string` |
| `MySQL.TestDatabase` | `string` |


example:

```go
env := NewEnvFile(".env")

db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.Database))
if err != nil {
    return err
}

defer db.Close()
```

> [!NOTE]
> You can find a `.env` example file [here](./.env_example)

#### time

Simple function to turn a `string` type datetime to the type `*time.Time`.

```go
func ToTime(str string) *time.Time
```

### Websocket

What's a websocket ?

A websocket is a connection that is kept alive to not overflow the HTTP requests. It's used in chat apps to facilitate the discussion between server and client.

Why using a websocket and how does it work ?

Using a websocket is going to help to not overflow the traffic and have a constant connection to the client for real-time communication. A websocket is also usefull to send events and have them interpreted from the client and from the server.

The websocket is only useable if you get an [otp](#otp).

![how it should be done](./request_explanation1.png)

else the websocket won't let you connect.

![how it should not be done](./request_explanation2.png)

#### client

the `Client` is the authenticated user, with his messages. The messages can be written or read using the `readMessage()` and `writeMessages()` function. The `Client` data structure looks like this.

|   Go Value   |       Type        | Description |
|--------------|-------------------|-------------|
| `connection` | `*websocket.Conn` | Websocket connection. |
|  `manager `  |    `*Manager`     | type struct for the manager. |
|   `egress`   |    `chan Event`   | channel with `Event` type. Used to write messages to the websocket connection. |

#### events

There are 2 types of events:

- `SendPixelEvent`
- `GetPixelEvent`

#### manager

CORS and Origins are an important part of the back-end. Without these, the back-end couldn't send anything to the front-end (example: issue #4 fixed by #5).

<img src="https://upload.wikimedia.org/wikipedia/commons/thumb/c/ca/Flowchart_showing_Simple_and_Preflight_XHR.svg/1920px-Flowchart_showing_Simple_and_Preflight_XHR.svg.png" width="700px" />

CORS (**C**ross-**O**rigin **R**esource **S**haring) are managed by adding them into the message header.

|             Header             |           Value         |
|--------------------------------|-------------------------|
| `Access-Control-Allow-Origin`  | `http://localhost:5173` |
| `Access-Control-Allow-Methods` |            `*`          |
| `Access-Control-Allow-Headers` |            `*`          |

For the allowed origins, there are only 3 accepted, else they're all refused.

|         Origins          | Accepted |
|--------------------------|----------|
| `http://localhost:8080`  |    ✅    |
| `https://localhost:8080` |    ✅    |
| `http://localhost:5173`  |    ✅    |
|           `*`            |    ❌    |

#### otp

OTP stands for One Time Password. It's used to authenticate users to let them access the websocket once having given their correct credentials. It is for security mesures, else everybody could access the websocket and it would mean that users could connect to multiple instances and put an infinite amount of pixels on the canvas.

### Tables

#### Colors

> [!NOTE]
> Colors are updated through the front-end using a constant variable (if changes are done in the front-end, please check if the values are getting alterated).

| Value | Color Value |
|-------|-------------|
|  `0`  |  `#FB3640`  |
|  `1`  |  `#0A2463`  |
|  `2`  |  `#80FF72`  |
|  `3`  |  `#FFF07C`  |
|  `4`  |  `#FFC2B4`  |
|  `5`  |  `#B3FFFC`  |
|  `6`  |  `#FC9E4F`  |
|  `7`  |  `#3A86FF`  |
|  `8`  |  `#000000`  |
|  `9`  |  `#FFFFFF`  |

#### Departments

| Value | Department |
|-------|------------|
|  `0`  |   `MMI`    |
|  `1`  |   `GEII`   |
|  `2`  |   `QLIO`   |
