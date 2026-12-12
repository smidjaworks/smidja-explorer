# Generates boards 230 to 238 (a picture for a tag, NSFW files, the Descriptions tab), drawn 2026-12-12:
#   python -X utf8 design/scripts/tag_nsfw_descriptions.py design/canvas/project
import sys

import boards_descriptions
import boards_nsfw
import boards_tag_picture

for mod in (boards_tag_picture, boards_nsfw, boards_descriptions):
    mod.write(sys.argv[1])
