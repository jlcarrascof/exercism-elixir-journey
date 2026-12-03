# Read the renovation note
note = input()

# Read the budget
budget = int(input())

# Read the price per cornice piece
price_per_piece = int(input())

# TODO: Count the number of words in the note
# Hint: Think about how words are separated in a sentence
word_count = len(note.split())

# TODO: Calculate how many complete pieces you can afford
# Hint: You can only buy whole pieces, not fractions!
pieces_can_buy = budget // price_per_piece

# Print the results
print(word_count)
print(pieces_can_buy)
