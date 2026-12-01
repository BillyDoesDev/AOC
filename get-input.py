#!/usr/bin/env python3
import os
import sys

import requests
from dotenv import load_dotenv

load_dotenv()

headers = {
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:127.0) Gecko/20100101 Firefox/127.0",
    "Cookie": f"session={os.getenv('COOKIES')}",
}

if len(sys.argv) < 3:
    print("Usage: python get-input.py https://path/to/url /path/to/output.txt")
    sys.exit(-1)

r = requests.get(sys.argv[1], headers=headers)

with open(sys.argv[2], mode="w", encoding="utf-8") as f:
    f.write(r.text)
