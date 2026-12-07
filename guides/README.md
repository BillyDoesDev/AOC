
```
BFS(graph, start):
    visited = {start}
    queue = [start]
    BFSVisit(graph, queue, visited)

BFSVisit(graph, queue, visited):
    if queue is empty: return

    node = remove_front(queue)
    for neighbor in graph[node]:
        if neighbor not in visited:
            add neighbor to visited
            add neighbor to back of queue

    BFSVisit(graph, queue, visited)


DFS(graph, node, visited):
    if node in visited: return

    add node to visited
    for neighbor in graph[node]:
        DFS(graph, neighbor, visited)


BFS(graph, start)
DFS(graph, start, empty_set)

```