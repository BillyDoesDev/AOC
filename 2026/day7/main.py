#!/usr/bin/env python3

import sys
from collections import defaultdict

import sympy as sp

sp_symbols = set()
# store string -> arr[matrix var, _x, _y]
node_to_sp_symbols = defaultdict(list)


def get_set_symbols(node: str):
    if node not in node_to_sp_symbols:
        nx, ny = sp.symbols(f"{node}_x {node}_y")
        n = sp.Matrix([nx, ny])
        node_to_sp_symbols[node].append(n)
        node_to_sp_symbols[node].append(nx)
        node_to_sp_symbols[node].append(ny)
    # else; default
    n, nx, ny = node_to_sp_symbols[node]
    return n, nx, ny


constraints = []

for line in sys.stdin:
    line = line.strip("\n")

    _ = line.split(" is ")
    node, rem = _[0], _[1]
    n, nx, ny = get_set_symbols(node)

    # rem has 3 possibilities: from, between, at
    if " from " in rem:
        _ = rem.split(" from ")
        coords, T1 = _[0], _[1]
        coords = list(map(int, coords.split(",")))

        t1, t1x, t1y = get_set_symbols(T1)
        constraints.append(n - sp.Matrix([t1x + coords[0], t1y + coords[1]]))

    elif "between " in rem:
        T1, T2 = rem[8:].split(" and ")
        t1, t1x, t1y = get_set_symbols(T1)
        t2, t2x, t2y = get_set_symbols(T2)
        constraints.append(n - (t1 + t2) / 2)

    else:
        coords = list(map(int, rem[3:].split(",")))
        constraints.append(n - sp.Matrix([*coords]))

equations = [component for constraint in constraints for component in constraint]
print(f"about to solve a total of {len(equations)} equations!")

xy_variables = []
for n, nx, ny in node_to_sp_symbols.values():
    xy_variables.append(nx)
    xy_variables.append(ny)

sol = sp.linsolve(equations, xy_variables)
sol_tup = next(iter(sol))
sol_dict = dict(zip(xy_variables, sol_tup))


t, tx, ty = node_to_sp_symbols["SHOVEL"]
print(f"Part 1: {sol_dict[tx]},{sol_dict[ty]}")

t, tx, ty = node_to_sp_symbols["X"]
print(f"Part 2: {sol_dict[tx]},{sol_dict[ty]}")
