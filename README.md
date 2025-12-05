
# Xpdisi API

API untuk Xpdisi Dashboard

## Tech Stack

- Golang [Bahasa Pemrograman]
- Golang versi ^v1.18

## Intalling

1. Clone repository
```cmd
git clone git@gitlab.temanbangsa.com:tembang/xpdisi/xpdisi-api.git
```

2. Install dependencies
```cmd
go mod tidy
```
3. Duplicate file `.env.example` kemudian rename file copy menjadi `.env.development`
4. Ubah isi dari `.env` sesuai dengan setup yang ada (database, dll), untuk
5. Import data dasar terdapat di folder script/initial.sql
6. Jalankan
```cmd
go run .
```
or
```cmd
gowatch
```

# Using Make

If you are in POSIX environment and you can have Make in your system, then you can use `make prep` to prepare your dev environment, then `make dev` to run the executable binary. Restoring full dump of prod database is as simple as `make restore`. Please see `Makefile` for more details.

## Preparation

If you already in an UNIX-like environment (like Linux or MacOS) or have WSL + Docker installed, please skip WSL, Docker and Ubuntu and go ahead to "Run" section.

### WSL

- Open Windows PowerShell then run this command, `wsl --install`
- You will be asked for credential like username and password
- Once succeed, you will be redirected to a bash shell of the Ubuntu instance from WSL
- How to access the Ubuntu instance:
  - Through PowerShell, just type "ubuntu" then enter.
  - Through Start Menu, the app name is "Ubuntu"

### Docker
- Download Docker Desktop for Windows from https://docs.docker.com/desktop/wsl/
- Once installed, open the Docker Desktop app then go to Settings
- In General tab, select "Use WSL 2 based engine."
- Apply & restart
- Login to our private registry, `docker login https://registry.temanbangsa.com` (please ask Bagus for credential)
- At this point, your Ubuntu instance will have Docker installed and ready to use.

### Ubuntu
- Install some important tools from Ubuntu, `sudo apt update && sudo apt install build-essential make`
- Install Golang (change the Golang version as you wish), `curl -L https://dl.google.com/go/go1.21.6.linux-amd64.tar.gz | sudo tar -xz -C /usr/bin`
- Add the Golang path into your PATH, `echo "export PATH=\$PATH:/usr/local/go/bin" >> ~/.bashrc`, then logout and login again into the Ubuntu instance
- You can symlink your directory in Windows into the Ubuntu for easier access. The Windows's drives are mapped under `/mnt`
```
herpiko@steam:~$ ln -s /mnt/c/Users/herpiko/source src
herpiko@steam:~$ ls src
NGSDK.cpp  VaRest  adjust_android_sdk  adjust_web_sdk  dotfiles  nct-auth-server-poc  q-sdk-android  repos  xpdisi-api
herpiko@steam:~$
```
- Please setup your Ubuntu instance as you wish, like installing SSH keys and stuff.

## Run
- Before you run any `make` command, please install the Golang dependency first, `go mod tidy`. Fetching the depedency under `make` command is known be to unreliable.
- `make prep`
  - This command will:
    - Spawn necessary containers for you, in this case: MariaDB and Redis
    - Migrate the database to the latest version based on the model in codebase
    - Import the seed data from 
  - In Windows, you may be asked for firewall permission, please allow it.
- `make dev`
  - This command will run your backend and the port is accessible from Windows.

## Database connection

If you want to access the database with your favourite database manager (like TablePlus, etc), please use the credential from .env.example (DB*).

If you are comfortable with terminal and want to access the database directly, please run `make dbshell`



