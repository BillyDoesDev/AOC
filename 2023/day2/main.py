import pathlib
import os
import re

spam = """Game 1: 3 blue, 4 red; 1 red, 2 green, 6 blue; 2 green
Game 2: 1 blue, 2 green; 3 green, 4 blue, 1 red; 1 green, 1 blue
Game 3: 8 green, 6 blue, 20 red; 5 blue, 4 red, 13 green; 5 green, 1 red
Game 4: 1 green, 3 red, 6 blue; 3 green, 6 red; 3 green, 15 blue, 14 red
Game 5: 6 red, 1 blue, 3 green; 2 blue, 1 red, 2 green"""

os.chdir(pathlib.Path(__file__).parent.resolve())
with open("input.txt") as f:
    sum = 0
    power = 0
    for line in f.readlines():
        id_ = int(line.split(":")[0].split(" ")[-1])
        x = line.split(":")[-1]
        statement = x.replace(",", " and").replace(";", " and").replace("blue", "<= 14").replace("red", "<= 12").replace("green", "<= 13")
        if eval(statement):
            sum += id_

        r = []
        g = []
        b = []
        for s in x.split(";"):
            for a in s.split(","):
                a = a.strip("\n")
                if a.endswith("blue"):
                    b.append(int(re.findall(r'\d+', a)[0]))
                elif a.endswith("red"):
                    r.append(int(re.findall(r'\d+', a)[0]))
                elif a.endswith("green"):
                    g.append(int(re.findall(r'\d+', a)[0]))
        r.sort()
        g.sort()
        b.sort()
        # print(r, g, b)
        power += r[-1] * g[-1] * b[-1]


    print(sum, power)