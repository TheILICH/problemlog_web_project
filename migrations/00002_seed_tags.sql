-- +goose Up

INSERT INTO tags (name, description) VALUES
    ('math',            'Number theory, formulas, parity'),
    ('brute force',     'Try all options, small constraints'),
    ('strings',         'String processing'),
    ('greedy',          'Take the locally best choice'),
    ('dp',              'Dynamic programming'),
    ('implementation',  'Just code what the statement says'),
    ('sortings',        'Sort first, then the answer is easy'),
    ('binary search',   'Search on the answer or in a sorted array'),
    ('data structures', 'Prefix sums, stacks, segment trees'),
    ('two pointers',    'Two indexes moving over an array'),
    ('graphs',          'BFS, DFS, shortest paths'),
    ('number theory',   'Divisors, primes, gcd')
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DELETE FROM tags
WHERE name IN ('math', 'brute force', 'strings', 'greedy', 'dp', 'implementation', 'sortings',
               'binary search', 'data structures', 'two pointers', 'graphs', 'number theory');
