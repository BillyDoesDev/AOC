import re

def get_prod(spam):
    a, b = spam[4:-1].split(",")
    return int(a) * int(b)

with open("input.txt") as f:
    sum_ = 0
    data = f.read()
    # x = re.findall(r"mul\(\d{1,3},\d{1,3}\)", line)
    x = re.findall(r"(mul\(\d+,\d+\))|(do\(\))|(don't\(\))", data)
    x = [[i for i in _ if i][0] for _ in x]

    activate = True
    for i in x:
        if i == "don't()":
            activate = False
        elif i == "do()":
            activate = True
        else:
            if activate:
                sum_ += get_prod(i)

    print(f"{sum_ = }")