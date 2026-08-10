import sys
import os

print("=================================================")
print(" Splsh Python Demo Application")
print("=================================================")
print(f"Python Version: {sys.version.split()[0]}")
print(f"PYTHONHOME:     {os.environ.get('PYTHONHOME', 'Not set')}")
print("=================================================")
