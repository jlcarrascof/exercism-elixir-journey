# Read the list of item prices (space-separated numbers)
prices = input()

# Read the seller's phone number
phone = input()

# TODO: Split the prices string and convert to numbers
# TODO: Calculate the product of the first two prices
price_list = [int(price) for price in prices.split()]

if len(price_list) >= 2:
    product = price_list[0] * price_list[1]
else:
    product = 0

# TODO: Check if phone number matches XXX-XXX-XXXX format
# Hint: A valid phone has exactly 12 characters with dashes at positions 3 and 7
def is_valid_phone(phone):
    if len(phone) != 12:
        return False
    if phone[3] != '-' or phone[7] != '-':
        return False
    # Check if all other characters are digits
    for i, char in enumerate(phone):
        if i != 3 and i != 7:
            if not char.isdigit():
                return False
    return True

if is_valid_phone(phone):
    phone_status = "Valid"
else:
    phone_status = "Invalid"

# Print the product of first two prices
print(product)

# Print "Valid" or "Invalid" for the phone number
print(phone_status)
