import os
import requests
from dotenv import load_dotenv

load_dotenv()

headers = {
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:127.0) Gecko/20100101 Firefox/127.0",
    "Cookie": f"session={os.getenv('COOKIES')}",
}
r = requests.get("https://adventofcode.com/2023/day/1/input", headers=headers)

calibration_lines = r.text

def get_first_digit(spam:str) -> str:
    for c in spam:
        if c.isdigit():
            return c

sum = 0
for line in calibration_lines.splitlines():
    sum += int(get_first_digit(line) + get_first_digit(line[::-1]))

print(f"{sum = }")
