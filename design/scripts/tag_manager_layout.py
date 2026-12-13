# Generates boards 242 and 243 (the tag manager's list and panel laid out again), drawn 2026-12-13:
#   python -X utf8 design/scripts/tag_manager_layout.py design/canvas/project
import sys

import boards_tag_manager_layout

boards_tag_manager_layout.write(sys.argv[1])
