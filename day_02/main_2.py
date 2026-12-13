colors = "roygbv"
order = "rvbgyo"

with open("input.txt", "r") as file:
    program = file.read().strip()

counts = {color: program.count(color) for color in colors}

current = 0
total_distance = 0

for ins in order:
    target = colors.index(ins)

    for _ in range(counts[ins]):
        distance = (target - current) % 6

        total_distance += 6 if distance == 0 else distance
        current = target

print(total_distance)
