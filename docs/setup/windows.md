# Development setup on Windows

Step-by-step setup of a Windows 11 PC for Kronos. The macOS version is
[macos.md](macos.md). Tool choices are recorded in
[AD-013](../arc42/decisions/AD-013-repository-layout-and-toolchain.md), and in
[AD-014](../arc42/decisions/AD-014-spring-boot-backend.md) and
[AD-015](../arc42/decisions/AD-015-aws-with-terraform.md).

**Status:** steps 1–4 verified on the owner's Windows PC on 2026-11-20
([evidence](../roadmap/records/step-1/increment-1.2-local-services.md)). Step 5
(Go) is written but its `winget` install is not yet verified; its checks
(`go version`, `go vet`, `go test`) passed on 2026-12-19 with Go installed from
the official zip ([evidence](../roadmap/records/step-1/increment-1.2-backend-skeleton.md)).
Steps 6–7 not yet. If an output differs from what is written, report it in the PR,
with the command and what you saw.

Rules for every step:

- Use **PowerShell** (Start menu > "Terminal" or "PowerShell").
- After installing a program, open a **new** terminal window. Old windows
  don't see newly installed programs. The terminal inside the Claude desktop
  app only sees them after restarting the app.
- You don't need an IDE: code is read in the pull requests.

| Step | What | Needed for |
| --- | --- | --- |
| 1 | winget check | Installing everything else |
| 2 | Git, GitHub CLI, the repository | Everything |
| 3 | Docker Desktop | Broker and database |
| 4 | Local services (broker, database) | Increment 1.2 onwards; verifies PR #6 |
| 5 | Go | Building and testing the backend |
| 6 | Python, pipx, PlatformIO, USB driver check | Building and flashing the firmware (PR C) |
| 7 | Terraform, AWS CLI | Only for the Bedrock prototype (EXP-003); skip for now |

## 1. Check winget

winget is Windows' built-in installer, used for most tools below.

```powershell
winget --version
```

Expect a version such as `v1.x.x`. If PowerShell says it is not recognized,
install "App Installer" from the Microsoft Store, then open a new terminal.

## 2. Git, GitHub CLI, and the repository

Git manages the code; the GitHub CLI (`gh`) signs you in to GitHub, which you
use to work with the repository and its pull requests.

1. Install both (skip any you already have; check with `git --version` and
   `gh --version`):

   ```powershell
   winget install --id Git.Git
   winget install --id GitHub.cli
   ```

2. Open a new terminal and check both:

   ```powershell
   git --version
   gh --version
   ```

   Expect a version line from each.
3. Sign in to GitHub: run `gh auth login`, then choose **GitHub.com**,
   **HTTPS**, **Yes** to authenticate Git, and **Login with a web browser**.
   Copy the one-time code shown, paste it in the browser page that opens, and
   approve.
4. Check: `gh auth status` should say "Logged in to github.com account Knos01".
5. If the repository is not on this PC yet, go to the folder where you keep
   projects and clone it:

   ```powershell
   gh repo clone Knos01/kronos
   cd kronos
   ```

6. Make your commits from this repository use GitHub's private noreply address
   instead of your personal e-mail (the repository must stay public-safe):

   ```powershell
   git config user.email "44501237+Knos01@users.noreply.github.com"
   ```

   Check: `git config user.email` prints that address.

## 3. Docker Desktop

Docker runs the broker and the database in containers, so you don't install
them directly.

1. Install:

   ```powershell
   winget install --id Docker.DockerDesktop
   ```

2. Restart the computer if the installer asks. Docker needs WSL2 (a Linux
   layer inside Windows) and may turn it on.

   If Docker Desktop or `wsl` reports that **virtualization is not enabled**
   (for example `HCS_E_HYPERV_NOT_INSTALLED`), CPU virtualization is off in
   the motherboard firmware:
   1. Check: Task Manager > Performance > CPU shows "Virtualization: Disabled".
   2. Restart and enter the BIOS (usually **Delete** or **F2** at the logo).
      On AMD boards enable **SVM Mode** (ASUS: F7 Advanced Mode > Advanced >
      CPU Configuration > SVM Mode); on Intel boards enable **Intel
      Virtualization Technology (VT-x)**. Save and exit (usually F10).
   3. In an **administrator** PowerShell run `wsl --install --no-distribution`,
      then restart.
   4. Check again: Task Manager shows "Virtualization: Enabled", and
      `wsl --status` shows no error.

   A Linux distribution such as Ubuntu is not needed; Docker brings its own.
3. Start **Docker Desktop** from the Start menu. Accepting its terms is your
   decision; signing in to a Docker account is optional.
4. Wait until the whale icon in the taskbar says Docker is running.
5. Check, in a new terminal:

   ```powershell
   docker version
   docker compose version
   docker run --rm hello-world
   ```

   Expect a Client and a Server section, a Compose version, then
   "Hello from Docker!".

## 4. Local services: broker and database

This step verifies the local-services change (PR #6 in the earlier private repository). It
uses the files in `infra/`: Mosquitto (port 1883, open to your home network
for the ESP32, login required) and PostgreSQL (port 5432, this PC only). Two
files hold secrets and are never committed: `infra\.env` and
`infra\mosquitto\config\passwd`.

Run everything from the `infra` folder of the repository:

```powershell
cd infra
```

1. **Database password.** Copy the example and edit the copy:

   ```powershell
   Copy-Item .env.example .env
   notepad .env
   ```

   Replace each `change-me` with a password of your choice (database, broker
   user `backend`, broker user `panel`), save, and close. Use letters, digits,
   and `-_.` only: they work in every shell. In step 2 type the same two broker
   passwords.
   This must come first: Docker Compose refuses to run while `.env` is missing.
2. **Broker users.** This asks you to type a password for `backend`, then for
   `panel`, each twice (nothing appears while you type):

   ```powershell
   docker compose run --rm mosquitto sh -c "mosquitto_passwd -c /mosquitto/config/passwd backend && mosquitto_passwd /mosquitto/config/passwd panel"
   ```

   Expect a new file `infra\mosquitto\config\passwd` with two lines of hashes.
   Keep the two passwords somewhere safe; the backend and the panel need them.
3. **Start:**

   ```powershell
   docker compose up -d
   docker compose ps
   ```

   Expect both `mosquitto` and `postgres` with status "Up" or "running".
   Windows may ask whether Docker may accept network connections: allow it
   on **private** networks, or the ESP32 cannot connect later.
4. **Broker log:**

   ```powershell
   docker compose logs mosquitto
   ```

   Expect a line `mosquitto version 2.0.22 running`. If you see "Unable to
   open pwfile" or a warning about the permissions of `passwd`, paste the log
   in the PR.
5. **Broker rules.** Use two terminals, both in `infra`. In each terminal, first
   read the passwords into variables. You type each once (it is shown while you
   type, but not kept in the history), and any character (`|`, `\`, `$`,
   spaces) works.
   Windows PowerShell 5.1 (built into Windows) breaks a password that contains
   a double quote (`"`), or a space together with a trailing backslash (`\`):
   the topic gets glued onto the password and `mosquitto_sub` answers "You must
   specify a topic". Either choose passwords without those patterns (re-run
   step 2 to change them), or use PowerShell 7 (`winget install --id
   Microsoft.PowerShell`, then open "PowerShell 7"), which passes them correctly.

   ```powershell
   $backendPw = Read-Host "backend password"
   $panelPw = Read-Host "panel password"
   ```

   1. Logins work and events arrive. Terminal 1 listens as the backend:

      ```powershell
      docker compose exec mosquitto mosquitto_sub -u backend -P $backendPw -t "home/task/+/done" -v
      ```

      Terminal 2 sends a press as the panel:

      ```powershell
      docker compose exec mosquitto mosquitto_pub -u panel -P $panelPw -t home/task/fountain/done -n -q 1
      ```

      Expect terminal 1 to print `home/task/fountain/done` with an empty or
      `(null)` payload. Stop it with Ctrl+C.
   2. Anonymous clients are refused:

      ```powershell
      docker compose exec mosquitto mosquitto_sub -t "home/#" -v
      ```

      Expect "Connection Refused: not authorised" or similar.
   3. The panel cannot publish state. Terminal 1 listens as the panel:

      ```powershell
      docker compose exec mosquitto mosquitto_sub -u panel -P $panelPw -t "home/task/+/state" -v
      ```

      Terminal 2 tries to publish a state as the panel:

      ```powershell
      docker compose exec mosquitto mosquitto_pub -u panel -P $panelPw -t home/task/fountain/state -m overdue
      ```

      Expect **nothing** in terminal 1: the broker drops the forbidden
      message. Stop terminal 1 with Ctrl+C.
6. **Database:**

   ```powershell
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

1. Install, and accept the administrator prompt Windows shows:

   ```powershell
   winget install --id GoLang.Go -e
   ```

2. Check, in a new terminal:

   ```powershell
   go version
   ```

   Expect `go version go1.27.x windows/amd64` or newer.
3. Run the backend checks from the repository root:

   ```powershell
   cd backend
   go vet ./...
   go test ./...
   ```

   Expect no output from `go vet` and a line starting with `ok` for each
   package that has tests. If `go` is not found, open a new terminal so the
   updated PATH is read.

## 6. PlatformIO (firmware) and the USB driver

PlatformIO builds the ESP32 firmware and flashes it over USB, from the
command line. It replaces the Arduino IDE for this project.

1. Install Python (PlatformIO is written in Python), then open a new terminal:

   ```powershell
   winget install --id Python.Python.3.12
   ```

   Check: `python --version` shows `Python 3.12.x`. If it opens the Microsoft
   Store instead, turn off the "python.exe" and "python3.exe" app aliases in
   Settings > Apps > Advanced app settings > App execution aliases, then open
   a new terminal.
2. Install pipx, which installs Python command-line tools in their own
   isolated space, then open a new terminal:

   ```powershell
   python -m pip install --user pipx
   python -m pipx ensurepath
   ```

3. Install PlatformIO, then open a new terminal:

   ```powershell
   pipx install platformio
   ```

   Check: `pio --version` shows `PlatformIO Core, version 6.x.x` or newer.
4. USB check. Plug in the ESP32 with the **data** USB-C cable, then run:

   ```powershell
   pio device list
   ```

   Expect a `COM` port (for example `COM3`) whose description mentions
   "CP210x" or "Silicon Labs". If no such port appears:
   - open Device Manager and look under "Ports (COM & LPT)" or "Other devices";
   - if the board shows with a warning sign, install the "CP210x USB to UART
     Bridge VCP" driver from the Silicon Labs website (your download), then
     unplug and replug the board.

   Write down the COM port; the firmware PR will need it.

## 7. Later: Terraform and the AWS CLI (Bedrock prototype only)

Skip this until the Bedrock prototype (EXP-003) starts. No AWS account is
needed to install them, and nothing here creates AWS resources.

```powershell
winget install --id Hashicorp.Terraform
winget install --id Amazon.AWSCLI
```

Check, in a new terminal: `terraform -version` shows `Terraform v1.x` and
`aws --version` shows `aws-cli/2.x`. Creating the AWS account and its keys,
and signing in with them, are separate steps that come with EXP-003.
