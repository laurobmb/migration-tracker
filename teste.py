import os
import re
from pathlib import Path
from playwright.sync_api import Playwright, sync_playwright, expect


def load_dotenv(path: str = ".env") -> None:
    env_file = Path(path)
    if not env_file.exists():
        return
    for line in env_file.read_text().splitlines():
        line = line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        key, val = line.split("=", 1)
        os.environ.setdefault(key.strip(), val.strip().strip('"').strip("'"))


load_dotenv()
BASE_URL = os.getenv("API_URL", "http://localhost:8082")
USERNAME = os.getenv("ADMIN_USER", "admin")
PASSWORD = os.getenv("ADMIN_PASSWORD", "")
if not PASSWORD:
    raise RuntimeError("Defina ADMIN_PASSWORD no arquivo .env ou nas variáveis de ambiente.")


def run(playwright: Playwright) -> None:
    browser = playwright.chromium.launch(headless=False)
    context = browser.new_context()
    page = context.new_page()
    page.goto(f"{BASE_URL}/login")
    page.get_by_role("textbox", name="Enter your username").click()
    page.get_by_role("textbox", name="Enter your username").fill(USERNAME)
    page.get_by_role("textbox", name="Enter your username").press("Tab")
    page.get_by_role("textbox", name="Enter your password").click()
    page.get_by_role("textbox", name="Enter your password").fill(PASSWORD)
    page.get_by_role("button", name="Sign In ").click()
    page.get_by_role("button", name=" New VM").click()
    page.locator("input[name=\"hostname\"]").click()
    page.locator("input[name=\"hostname\"]").fill("servidor1")
    page.locator("input[name=\"cluster\"]").click()
    page.locator("input[name=\"cluster\"]").fill("cluster1")
    page.locator("input[name=\"wave\"]").click()
    page.locator("input[name=\"wave\"]").fill("sprint1")
    page.locator("select[name=\"type\"]").select_option("warm")
    page.get_by_role("button", name="Register").click()
    page.get_by_title("Update Status").click()

    page.locator("#modalStatus").select_option("APPROVED")
    page.get_by_title("Update Status").click()
    page.locator("#modalNote").fill("aprovada")
    page.get_by_role("button", name="Save").click()

    page.get_by_title("Update Status").click()
    page.locator("#modalStatus").select_option("APPROVED")
    page.locator("#modalNote").fill("approved")
    page.get_by_role("button", name="Save").click()
    page.get_by_title("Update Status").click()

    page.locator("#modalStatus").select_option("MIGRATING")
    page.locator("#modalNote").fill("Automação via Playwright")

    with page.expect_navigation():
        page.click("#modalUpdate button[type='submit']")

    page.goto(f"{BASE_URL}/dashboard")
    page.get_by_title("Update Status").click()

    # ---------------------
    context.close()
    browser.close()


with sync_playwright() as playwright:
    run(playwright)

