colors = "roygbv"

with open("input.txt", "r") as file:
    program = file.read().strip()


current = 0
total_distance = 0

for ins in program:
    target = colors.index(ins)
    distance = (target - current) % 6

    total_distance += 6 if distance == 0 else distance
    current = target

print(total_distance)
