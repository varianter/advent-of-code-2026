from itertools import product

input = open("in.txt").read().splitlines()

def silver(barcodes: list[str]) -> int:
    count = 0
    
    for barcode in barcodes:
        if barcode == '?' * len(barcode):
            count += 1
            continue

        relevant_letters = set(barcode) - {'?'}

        for length in range(1, len(barcode) + 1):
            # Try 1, 2, 3 ... letter combinations, return on first hit
            for combo in product(relevant_letters, repeat=length):
                attempt = ''.join(combo)

                printed = (attempt * len(barcode))[:len(barcode)]

                # Does this match the barcode
                match = all(b == '?' or b == p for b, p in zip(barcode, printed))

                if match:
                    print("Match: ", barcode, printed )
                    count += len(combo)
                    break

            if match: break

    return count

def gold(lines: list[str]) -> int:
    barcode = ''.join(lines)

    relevant_letters = 'roygbv'

    for length in range(1, len(barcode) + 1):
        pattern_ok = True

        # Try 1, 2, 3 ... letter combinations, return on first hit
        for j in range(length):
            group = barcode[j::length]

            # Check if group can have a valid solution
            if not any(all(b == '?' or b == c for b in group) for c in 'roygbv'):
                pattern_ok = False
                break       

            print(barcode, group)

        if pattern_ok == True:
            return length



    print(barcode)

#print(silver(input))
print(gold(input))