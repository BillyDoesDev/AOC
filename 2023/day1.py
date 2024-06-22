import os
import requests
from dotenv import load_dotenv

load_dotenv()

digit_map = {
    "one": "1",
    "two": "2",
    "three": "3",
    "four": "4",
    "five": "5",
    "six": "6",
    "seven": "7",
    "eight": "8",
    "nine": "9",
}


def get_first_digit(spam: str) -> str:
    for c in spam:
        if c.isdigit():
            return c


def get_digits(spam: str) -> int:
    i1 = i2 = 999
    i1_end = i2_end = -999
    
    d1 = d2 = d1_end = d2_end = ""

    no_digits = no_digits_in_words = True

    first_index_found = False
    for index, c in enumerate(spam):
        if c.isdigit():
            no_digits = False
            if not first_index_found:
                i1 = index
                d1 = c
                first_index_found = True

            i1_end = index
            d1_end = c

    hit_map = {}  # maps index:digit_found
    for digit in digit_map:
        temp = spam.find(digit)
        if temp > -1:
            hit_map[temp] = digit

    if hit_map:
        no_digits_in_words = False
        temp = list(hit_map.keys())
        temp.sort()
        i2 = temp[0]
        i2_end = temp[-1]
        d2 = digit_map[hit_map[i2]]
        d2_end = digit_map[hit_map[i2_end]]

    if no_digits_in_words:
        # no i2 or i2_end, so no d2 or d2_end either
        first_digit = d1
        second_digit = d1_end

    elif no_digits:
        # no i1 or i1_end, so no d1 or d1_end either
        first_digit = d2
        second_digit = d2_end
    
    else:
        # we have all vars
        first_digit = d1 if i1 < i2 else d2
        second_digit = d1_end if i1_end > i2_end else d2_end

    return int(first_digit + second_digit)


def part_1(lines: str) -> None:
    sum = 0
    for line in lines.splitlines():
        sum += int(get_first_digit(line) + get_first_digit(line[::-1]))

    print(f"{sum = }")


def part_2(lines: str) -> None:
    sum = 0
    with open("log.txt", mode="w", encoding="utf-8") as f:
        for index, line in enumerate(lines.splitlines()):
            digits = get_digits(line)
            sum += digits
            f.write(
                f"{'[WARN]' if len(str(digits)) != 2 else ''} [# {str(index+1).ljust(4)}] | number: {digits} | sum: {str(sum).ljust(6)} | {line}\n"
            )

    print(f"{sum = }")


if __name__ == "__main__":
    headers = {
        "User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:127.0) Gecko/20100101 Firefox/127.0",
        "Cookie": f"session={os.getenv('COOKIES')}",
    }
    r = requests.get("https://adventofcode.com/2023/day/1/input", headers=headers)
    calibration_lines = r.text
    part_2(calibration_lines)

    # with open("input") as f:
    #     part_2(f.read())

    # print(get_digits("cjfjpcrpcn7rlrlrxslmhpt56189"))
    # print(get_digits("bzxt439"))
    # print(get_digits("fourone5"))
    # print(get_digits("threeight"))
    # print(get_digits("mhcvqmsg7bdj"))
    # print(get_digits("two1nine"))
    # print(get_digits("eightwothree"))
    # print(get_digits("abcone2threexyz"))
    # print(get_digits("xtwone3four"))
    # print(get_digits("4nineeightseven2"))
    # print(get_digits("zoneight234"))
    # print(get_digits("7pqrstsixteen"))
    # print(get_digits("treb7uchet"))
