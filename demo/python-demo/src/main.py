import sys
import os
from services.greeting import format_greeting

def main():
    print("=================================================")
    print(" Splsh Python Multi-File Demo Application")
    print("=================================================")
    print(f"Python Version: {sys.version.split()[0]}")
    print(f"PYTHONHOME:     {os.environ.get('PYTHONHOME', 'Not set')}")
    print("Service Output: ", format_greeting("Developer"))
    print("=================================================")

if __name__ == "__main__":
    main()
