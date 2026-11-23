import io
p = "design/project/UiModels.dc.html"
s = io.open(p, encoding="utf-8").read()
X = '<x-import component-from-global-scope="AtelierPaper.%s"'
a = s.index('<div style="display: flex; flex-direction: column; gap: 4px"><span style="font-size: 20px; font-weight: 600">Captions</span>')
b = s.index('</div>\n\n</div>\n</div>\n</x-dc>')
def state(tone, word, text):
    return '<div style="display: flex; align-items: baseline; gap: 10px">' + (X % 'Status') + ' tone="%s">%s</x-import><span style="color: var(--mute)">%s</span></div>' % (tone, word, text)
new = ('<div style="display: flex; flex-direction: column; gap: 4px"><span style="font-size: 20px; font-weight: 600">Captions with Qwen</span><span style="color: var(--mute)">A sentence or two about each image, written by a Qwen vision model. The app does not run Qwen itself: you start it in a local server such as llama.cpp, LM Studio or Ollama, and the app sends it images.</span></div>\n'
  '<div style="display: flex; flex-direction: column; gap: 10px; padding: 12px; border-radius: 8px; background: var(--raised)">\n'
  '<div style="display: flex; justify-content: space-between; align-items: center"><span style="font-weight: 600">Local caption server</span>' + (X % 'Status') + ' tone="ok">Connected</x-import></div>\n'
  + (X % 'Field') + ' ground="panel" label="Address" value="http://localhost:8080/v1" style="display: block"></x-import>\n'
  + (X % 'Field') + ' ground="panel" label="Model name" value="qwen2.5-vl-7b-instruct" style="display: block"></x-import>\n'
  '<div style="display: flex; flex-wrap: wrap; align-items: center; gap: 8px">' + (X % 'Button') + ' size="sm">Test the connection</x-import><span style="color: var(--mute)">Answered in 1.8 s with a caption for a test image</span></div>\n'
  '</div>\n'
  '<div style="display: flex; flex-direction: column; gap: 6px">\n<span style="font-size: 12px; font-weight: 600; color: var(--mute)">Other states of the server</span>\n'
  + state("idle", "Not set up", "No address yet. Captions are off; everything else works.") + "\n"
  + state("warn", "Not running", "Nothing answers at this address. Start the server; captions wait in the queue.") + "\n"
  + state("danger", "Wrong model", "The server answers but has no model with this name, or the model cannot read images.") + "\n"
  '</div>\n'
  '<span style="color: var(--mute)">Captions run when the tagger is idle, since both need the graphics card. They run only on this computer unless you add a remote server under Privacy in Settings.</span>\n')
s = s[:a] + new + s[b:]
io.open(p, "w", encoding="utf-8", newline="\n").write(s)
print(s.count("<div"), s.count("</div>"))
