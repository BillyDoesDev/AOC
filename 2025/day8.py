red_tiles = """7,1
11,1
11,7
9,7
9,5
2,5
2,3
7,3
"""

with open("input.txt") as f:
    red_tiles = f.read()

red_tiles = red_tiles.splitlines()
red_tiles = [tuple(map(int, tile.split(","))) for tile in red_tiles]


tiles_of_interest = set()


def get_tiles_of_interest(idx):
    start, stop = red_tiles[0], red_tiles[-1]

    for tile in red_tiles:
        if tile[idx] == start[idx]:
            tiles_of_interest.add(tile)
        else:
            break

    for tile in red_tiles[::-1]:
        if tile[idx] == stop[idx]:
            tiles_of_interest.add(tile)
        else:
            break


# # sort by x: width
# red_tiles.sort(key=lambda x: x[0])
# get_tiles_of_interest(0)

# # sort by y: height
# red_tiles.sort(key=lambda x: x[1])
# get_tiles_of_interest(1)

# tiles_of_interest = list(tiles_of_interest)
# N = len(tiles_of_interest)

# area = -1
# for i in range(N):
#     x1, y1 = tiles_of_interest[i]
#     for j in range(i + 1, N):
#         x2, y2 = tiles_of_interest[j]
#         area = max(area, (abs(x1 - x2) + 1) * (abs(y1 - y2) + 1) )

area = -1
for i in range(len(red_tiles)):
    x1, y1 = red_tiles[i]
    for j in range(i + 1, len(red_tiles)):
        x2, y2 = red_tiles[j]
        area = max(area, (abs(x1 - x2) + 1) * (abs(y1 - y2) + 1) )

print(area)
