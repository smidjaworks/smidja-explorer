# Generates boards 244 to 248 (the tag manager in a wide window: four directions at four widths), drawn 2026-12-14:
#   python -X utf8 design/scripts/tag_manager_widths.py design/canvas/project
import sys

import boards_tag_manager_widths

boards_tag_manager_widths.write(sys.argv[1])
