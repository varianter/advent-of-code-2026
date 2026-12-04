file = open("day_two.txt")
program = file.readline()
file.close()

pattern = "roygbv"
path_length = len(program)
path = pattern * path_length

total = 0
for i in program:
    index = path.find(i)
    path = path[index:]
    if index == 0:
        index = 6

    if index == -1:
        break

    print(index)

    total += index
print(total)
