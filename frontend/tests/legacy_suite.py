"""Current noncommercial regression entry; requires the isolated Master fixture."""
from pathlib import Path
import subprocess
subprocess.run(["node", str(Path(__file__).with_name("regression.mjs"))], check=True)
