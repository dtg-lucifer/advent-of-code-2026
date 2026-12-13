import fs from "fs";

const input = fs
    .readFileSync("input.txt", "utf-8")
    .trim()
    .split("\n")
    .map((x: string) => Number(x.trim()));

function most_occuring(input: number[]) {
    const counters: Record<string, number> = {};

    for (const item of input) {
        counters[item] = counters[item] + 1 || 1;
    }

    const entries = Object.entries(counters).sort((a, b) => b[1] - a[1]);

    return entries.slice(0, 3).map(([id]) => Number(id));
}

function least_occuring(input: number[]) {
    const counters: Record<string, number> = {};

    for (const item of input) {
        counters[item] = counters[item] + 1 || 1;
    }

    const entries = Object.entries(counters).sort((a, b) => a[1] - b[1]);

    return entries.slice(0, 3).map(([id]) => Number(id));
}

const output = least_occuring(input).reduce((a, n) => a * n, 1);

console.log(output);
