def freq(key, spam):
    count = 0
    i = 0
    while spam[i] <= key:
        if key == spam[i]:
            count += 1
        i += 1
    return count


with open("input.txt", mode="r", encoding="utf-8") as f:
    list1 = []
    list2 = []
    for line in f.readlines():
        _ = line.split(" ")
        list1.append(int(_[0]))
        list2.append(int(_[-1]))
    
    list1.sort()
    list2.sort()
    sum = 0
    sum2 = 0
    for i in range(len(list1)):
        sum += abs(list1[i] - list2[i])
        sum2 += list1[i] * freq(list1[i], list2)

    print(f"{sum = }")
    print(f"{sum2 = }")
