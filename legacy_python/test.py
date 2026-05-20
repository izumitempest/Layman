num1 = 4
num2 = 3
num3 = 6

total = num1 + num2 + num3
print(total)


# Write a program that checks if a given integer is prime or not

n = int(input("Enter number: "))

if n > 1:
    for i in range(2, n):
        if n % i == 0:
            print("Not prime")
            break
    else:
        print("Prime")
else:
    print("Not prime")