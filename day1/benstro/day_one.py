file = open("day_one.txt", "r")

input = []
for line in file:
    input.append(line.strip())
file.close()

d = {}
for x in input:
    y = str(x)
    if y in d:
        d[y] = d[y] + 1
    else:
        d[y] = 1

first = max(d, key=d.get)
d.pop(first)

second = max(d, key=d.get)
d.pop(second)

third = max(d, key=d.get)

print(first)
print(second)
print(third)
print(int(first) * int(second) * int(third))

## Part 2
first = min(d, key=d.get)
d.pop(first)

second = min(d, key=d.get)
d.pop(second)

third = min(d, key=d.get)

print(first)
print(second)
print(third)
print(int(first) * int(second) * int(third))
