# Read the sentence from the guest list
sentence = input()

# Read the ticket prices (one per line until end of input)
price_list = []
try:
    while True:
        price = input()
        price_list.append(float(price))
except EOFError:
    pass

# TODO: Count how many words in the sentence start with a vowel (a, e, i, o, u)
# Hint: Split the sentence into words and check the first letter of each word
vowel_count = 0
words = sentence.split()
vowels = {'a', 'e', 'i', 'o', 'u'}

for word in words:
    if word and word[0].lower() in vowels:
        vowel_count += 1

# TODO: Sum the last two prices
if len(price_list) >= 2:
    sum_last_two = price_list[-1] + price_list[-2]
elif len(price_list) == 1:
    sum_last_two = price_list[0]
else:
    sum_last_two = 0

# Print the results
print(vowel_count)
print(sum_last_two)
