# Development setup on macOS

Step-by-step setup of a Mac for Kronos. The Windows version is
[windows.md](windows.md). Tool choices are recorded in
[AD-013](../arc42/decisions/AD-013-repository-layout-and-toolchain.md), and in
[AD-014](../arc42/decisions/AD-014-spring-boot-backend.md) and
[AD-015](../arc42/decisions/AD-015-aws-with-terraform.md).

**Status: written, not yet verified on a Mac.** The same steps passed on
Windows ([evidence](../roadmap/records/step-1/increment-1.2-local-services.md)).
If an output differs from what is written, report it in the PR, with the
command and what you saw.

Rules for every step:

- Use the **Terminal** app (Applications > Utilities > Terminal).
- After installing a program, open a **new** Terminal window if the command
  is not found.
- You don't need an IDE: code is read in the pull requests.

| Step | What | Needed for |
| --- | --- | --- |
| 1 | Homebrew | Installing everything else |
| 2 | Git, GitHub CLI, the repository | Everything |
| 3 | Docker Desktop | Broker and database |
| 4 | Local services (broker, database) | Increment 1.2 onwards; verifies PR #6 |
| 5 | Go | Building and testing the backend |
| 6 | pipx, PlatformIO, USB check | Building and flashing the firmware (PR C) |
| 7 | Terraform, AWS CLI | Only for the Bedrock prototype (EXP-003); skip for now |

## 1. Homebrew

Homebrew is the usual package manager for macOS, used for most tools below.

1. Check whether you have it: `brew --version`. If it prints a version, go to
   step 2.
2. Otherwise, install it with the command shown on the Homebrew website
   (brew.sh), which is currently:

   ```sh
   /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
   ```

   It asks for your Mac password and may install Apple's command-line tools.
   At the end it prints "Next steps" with two or three commands that add
   `brew` to your shell; run them exactly as printed.
3. Check, in a new Terminal window: `brew --version`.

## 2. Git, GitHub CLI, and the repository

Git manages the code; the GitHub CLI (`gh`) signs you in to GitHub, which you
use to work with the repository and its pull requests.

1. Install both:

   ```sh
   brew install git gh
   ```

2. Check: `git --version` and `gh --version` each print a version.
3. Sign in to GitHub: run `gh auth login`, then choose **GitHub.com**,
   **HTTPS**, **Yes** to authenticate Git, and **Login with a web browser**.
   Copy the one-time code shown, paste it in the browser page that opens, and
   approve.
4. Check: `gh auth status` should say "Logged in to github.com account Knos01".
5. If the repository is not on this Mac yet, go to the folder where you keep
   projects and clone it:

   ```sh
   gh repo clone Knos01/kronos
   cd kronos
   ```

6. Make your commits from this repository use GitHub's private noreply address
   instead of your personal e-mail (the repository must stay public-safe):

   ```sh
   git config user.email "44501237+Knos01@users.noreply.github.com"
   ```

   Check: `git config user.email` prints that address.

## 3. Docker Desktop

Docker runs the broker and the database in containers, so you don't install
them directly.

1. Download Docker Desktop from docker.com and choose **Apple silicon** or
   **Intel** to match your Mac (Apple menu > About This Mac: "Chip").
2. Open the `.dmg`, drag Docker to Applications, and start it. Accepting its
   terms is your decision; signing in to a Docker account is optional.
3. Wait until the whale icon in the menu bar says Docker is running.
4. Check, in a new Terminal window:

   ```sh
   docker version
   docker compose version
   docker run --rm hello-world
   ```

   Expect a Client and a Server section, a Compose version, then
   "Hello from Docker!".

## 4. Local services: broker and database

This step verifies the local-services change (PR #6 in the earlier private repository). It
uses the files in `infra/`: Mosquitto (port 1883, open to your home network
for the ESP32, login required) and PostgreSQL (port 5432, this Mac only). Two
files hold secrets and are never committed: `infra/.env` and
`infra/mosquitto/config/passwd`.

Run everything from the `infra` folder of the repository:

```sh
cd infra
```

1. **Database password.** Copy the example and edit the copy:

   ```sh
   cp .env.example .env
   open -e .env
   ```

   Replace each `change-me` with a password of your choice (database, broker
   user `backend`, broker user `panel`), save, and close. Use letters, digits,
   and `-_.` only: they work in every shell. In step 2 type the same two broker
   passwords.
   This must come first: Docker Compose refuses to run while `.env` is missing.
2. **Broker users.** This asks you to type a password for `backend`, then for
   `panel`, each twice (nothing appears while you type):

   ```sh
   docker compose run --rm mosquitto sh -c "mosquitto_passwd -c /mosquitto/config/passwd backend && mosquitto_passwd /mosquitto/config/passwd panel"
   ```

   Expect a new file `infra/mosquitto/config/passwd` with two lines of hashes.
   Keep the two passwords somewhere safe; the backend and the panel need them.
3. **Start:**

   ```sh
   docker compose up -d
   docker compose ps
   ```

   Expect both `mosquitto` and `postgres` with status "Up" or "running".
   macOS may ask whether Docker may accept incoming network connections:
   allow it, or the ESP32 cannot connect later.
4. **Broker log:**

   ```sh
   docker compose logs mosquitto
   ```

   Expect a line `mosquitto version 2.0.22 running`. If you see "Unable to
   open pwfile" or a warning about the permissions of `passwd`, paste the log
   in the PR.
5. **Broker rules.** Use two Terminal windows, both in `infra`. In each window,
   first read the passwords into variables; you type them once, they don't
   appear on screen or in the history, and any character works.

   ```sh
   read -rs "BACKEND_PW?backend password: "; echo
   read -rs "PANEL_PW?panel password: "; echo
   ```

   (This is zsh, the default Mac shell.)

   1. Logins work and events arrive. Window 1 listens as the backend:

      ```sh
      docker compose exec mosquitto mosquitto_sub -u backend -P "$BACKEND_PW" -t "home/task/+/done" -v
      ```

      Window 2 sends a press as the panel:

      ```sh
      docker compose exec mosquitto mosquitto_pub -u panel -P "$PANEL_PW" -t home/task/fountain/done -n -q 1
      ```

      Expect window 1 to print `home/task/fountain/done` with an empty or
      `(null)` payload. Stop it with Ctrl+C.
   2. Anonymous clients are refused:

      ```sh
      docker compose exec mosquitto mosquitto_sub -t "home/#" -v
      ```

      Expect "Connection Refused: not authorised" or similar.
   3. The panel cannot publish state. Window 1 listens as the panel:

      ```sh
      docker compose exec mosquitto mosquitto_sub -u panel -P "$PANEL_PW" -t "home/task/+/state" -v
      ```

      Window 2 tries to publish a state as the panel:

      ```sh
      docker compose exec mosquitto mosquitto_pub -u panel -P "$PANEL_PW" -t home/task/fountain/state -m overdue
      ```

      Expect **nothing** in window 1: the broker drops the forbidden message.
      Stop window 1 with Ctrl+C.
6. **Database:**

   ```sh
   docker compose exec postgres psql -U kronos -d kronos -c "select version();"
   ```

   Use your own values if you changed `POSTGRES_USER` or `POSTGRES_DB`.
   Expect one line starting with `PostgreSQL 17.12`.
7. **Stop** when you're done (data is kept): `docker compose down`.

Post the result of steps 3–6 as a comment on PR #6, even if all went as
expected.

## 5. Go

The backend is written in Go ([AD-017](../arc42/decisions/AD-017-go-backend.md)).
The minimum version is the `go` line of `backend/go.mod` (1.27.5); an older
Go 1.21 or later downloads that version automatically the first time it runs a
command in `backend/`.

1. Install:

   ```sh
   brew install go
   ```

2. Check, in a new Terminal window:

   ```sh
   go version
   ```

   Expect `go version go1.27.x darwin/arm64` or newer.
3. Run the backend checks from the repository root:

   ```sh
   cd backend
   go vet ./...
   go test ./...
   ```

   Expect no output from `go vet` and a line starting with `ok` for each
   package that has tests. If `go` is not found, open a new terminal so the
   updated PATH is read.

## 6. PlatformIO (firmware) and the USB check

PlatformIO builds the ESP32 firmware and flashes it over USB, from the
command line. It replaces the Arduino IDE for this project.

1. Install pipx, which installs Python command-line tools in their own
   isolated space (Homebrew brings the Python it needs):

   ```sh
   brew install pipx
   pipx ensurepath
   ```

   Open a new Terminal window.
2. Install PlatformIO:

   ```sh
   pipx install platformio
   ```

   Check: `pio --version` shows `PlatformIO Core, version 6.x.x` or newer.
3. USB check. Plug in the ESP32 with the **data** USB-C cable, then run:

   ```sh
   pio device list
   ```

   Expect a port such as `/dev/cu.usbserial-XXXX` or `/dev/cu.SLAB_USBtoUART`
   whose description mentions "CP210x" or "Silicon Labs". The Arduino IDE
   already recognized this board on your Mac, so no driver should be needed.
   Write down the port name; the firmware PR will need it.

## 7. Later: Terraform and the AWS CLI (Bedrock prototype only)

Skip this until the Bedrock prototype (EXP-003) starts. No AWS account is
needed to install them, and nothing here creates AWS resources.

```sh
brew tap hashicorp/tap
brew install hashicorp/tap/terraform awscli
```

Check: `terraform -version` shows `Terraform v1.x` and `aws --version` shows
`aws-cli/2.x`. Creating the AWS account and its keys, and signing in with
them, are separate steps that come with EXP-003.
