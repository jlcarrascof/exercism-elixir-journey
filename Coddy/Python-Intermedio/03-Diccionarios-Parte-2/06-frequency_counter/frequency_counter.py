def frequency_counter(data_list):
    frequency = {}
    for item in data_list:
        frequency[item] = frequency.get(item, 0) + 1
    return frequency
