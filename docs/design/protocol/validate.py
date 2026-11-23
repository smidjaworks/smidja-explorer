"""Checks the golden transcripts against schema.json.

A stand-in until the Go and Zig test suites exist. Needs the `jsonschema`
package. Run from anywhere:

    python validate.py

Exit code 0 means every transcript is consistent with the schema and with its
entry in golden/manifest.json.
"""
import io
import json
import os
import sys

import jsonschema

HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = os.path.join(HERE, 'golden')
MAX_LINE = 8 * 1024 * 1024


def load(path):
    with io.open(path, encoding='utf-8') as f:
        return json.load(f)


SCHEMA = load(os.path.join(HERE, 'schema.json'))
jsonschema.Draft202012Validator.check_schema(SCHEMA)


def errors_for(value, ref):
    v = jsonschema.Draft202012Validator({'$ref': ref, '$defs': SCHEMA['$defs']})
    return [e.message for e in v.iter_errors(value)]


def check(entry):
    name = entry['file']
    raw = entry.get('raw', False)
    requests_valid = entry.get('requests_valid', True)
    problems = []
    with io.open(os.path.join(GOLDEN, name), encoding='utf-8', newline='') as f:
        text = f.read()
    if '\r' in text:
        problems.append('contains a carriage return')
    if not text.endswith('\n'):
        problems.append('last line has no line feed')
    lines = text.split('\n')[:-1]
    if len(lines) % 2:
        problems.append('odd number of lines; expected request and response pairs')
    for n in range(0, len(lines) - 1, 2):
        where = '%s:%d' % (name, n + 1)
        req_line, resp_line = lines[n], lines[n + 1]
        if max(len(req_line.encode('utf-8')), len(resp_line.encode('utf-8'))) + 1 > MAX_LINE:
            problems.append(where + ' line too long')

        resp = json.loads(resp_line)
        for m in errors_for(resp, '#/$defs/response'):
            problems.append('%s response: %s' % (where, m))

        if raw:
            # The request is sent byte for byte and must not be a valid request.
            try:
                req = json.loads(req_line)
                if not errors_for(req, '#/$defs/request'):
                    problems.append(where + ' is a valid request in a raw transcript')
            except ValueError:
                pass
            if resp.get('id') != 0 or resp.get('error', {}).get('code') != 'bad_request':
                problems.append(where + ' must be answered with id 0 and bad_request')
            continue

        req = json.loads(req_line)
        req_errors = errors_for(req, '#/$defs/request')
        if requests_valid:
            for m in req_errors:
                problems.append('%s request: %s' % (where, m))
        else:
            code = resp.get('error', {}).get('code')
            if code != 'bad_request':
                problems.append(where + ' must be answered with bad_request')
            stateful = 'already sent' in resp.get('error', {}).get('message', '')
            if not req_errors and not stateful:
                problems.append(where + ' request is valid; it does not belong in this transcript')

        if resp.get('id') != req.get('id'):
            problems.append(where + ' response id differs from request id')

        if 'result' in resp and requests_valid:
            method = req['method']
            ref = '#/$defs/result_' + method
            if method == 'thumbnail' and req.get('params', {}).get('probe'):
                ref += '_probe'
            for m in errors_for(resp['result'], ref):
                problems.append('%s result: %s' % (where, m))
    return len(lines) // 2, problems


def main():
    manifest = load(os.path.join(GOLDEN, 'manifest.json'))
    listed = {e['file'] for e in manifest['transcripts']}
    on_disk = {f for f in os.listdir(GOLDEN) if f.endswith('.jsonl')}
    failed = False
    for f in sorted(on_disk ^ listed):
        print('FAIL %s: in the folder or the manifest, but not both' % f)
        failed = True
    codes, methods = set(), set()
    for entry in manifest['transcripts']:
        if entry['file'] not in on_disk:
            continue
        pairs, problems = check(entry)
        for p in problems:
            print('FAIL ' + p)
        failed = failed or bool(problems)
        print('%-22s %-6s %2d pairs  %s' % (entry['file'], entry['mode'], pairs, 'ok' if not problems else 'FAILED'))
        with io.open(os.path.join(GOLDEN, entry['file']), encoding='utf-8') as f:
            for line in f:
                try:
                    o = json.loads(line)
                except ValueError:
                    continue
                if isinstance(o, dict):
                    if 'error' in o:
                        codes.add(o['error']['code'])
                    if entry.get('requests_valid', True) and not entry.get('raw') and 'method' in o:
                        methods.add(o['method'])
    all_codes = set(SCHEMA['$defs']['error']['properties']['code']['enum'])
    all_methods = set(SCHEMA['$defs']['request']['properties']['method']['enum'])
    for what, missing in (('error code', all_codes - codes), ('method', all_methods - methods)):
        for m in sorted(missing):
            print('FAIL no transcript covers %s %s' % (what, m))
            failed = True
    print('covered: %d of %d methods, %d of %d error codes' % (
        len(methods & all_methods), len(all_methods), len(codes & all_codes), len(all_codes)))
    return 1 if failed else 0


if __name__ == '__main__':
    sys.exit(main())
