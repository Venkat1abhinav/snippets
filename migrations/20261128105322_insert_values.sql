
-- +goose Up

-- +goose StatementBegin
INSERT INTO snippets (title, content, created, expires)
VALUES
    (
        'The Tyger',
        'Tyger Tyger, burning bright,
In the forests of the night,
What immortal hand or eye,
Could frame thy fearful symmetry?

— William Blake',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'Hope Is the Thing with Feathers',
        '“Hope” is the thing with feathers—
That perches in the soul—
And sings the tune without the words—
And never stops—at all—

— Emily Dickinson',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'I Wandered Lonely as a Cloud',
        'I wandered lonely as a cloud
That floats on high o’er vales and hills,
When all at once I saw a crowd,
A host, of golden daffodils;

— William Wordsworth',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'Ozymandias',
        'I met a traveller from an antique land,
Who said: Two vast and trunkless legs of stone
Stand in the desert. Near them, on the sand,
Half sunk, a shattered visage lies

— Percy Bysshe Shelley',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'A Psalm of Life',
        'Tell me not, in mournful numbers,
Life is but an empty dream!
For the soul is dead that slumbers,
And things are not what they seem.

— Henry Wadsworth Longfellow',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'The Raven',
        'Once upon a midnight dreary, while I pondered, weak and weary,
Over many a quaint and curious volume of forgotten lore—
While I nodded, nearly napping, suddenly there came a tapping,
As of some one gently rapping, rapping at my chamber door.

— Edgar Allan Poe',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'A Red, Red Rose',
        'O my Luve is like a red, red rose
That’s newly sprung in June
O my Luve is like the melody
That’s sweetly played in tune

— Robert Burns',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'Sonnet 18',
        'Shall I compare thee to a summer’s day?
Thou art more lovely and more temperate:
Rough winds do shake the darling buds of May,
And summer’s lease hath all too short a date

— William Shakespeare',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'Invictus',
        'Out of the night that covers me,
Black as the pit from pole to pole,
I thank whatever gods may be
For my unconquerable soul.

— William Ernest Henley',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    ),
    (
        'The New Colossus',
        'Not like the brazen giant of Greek fame,
With conquering limbs astride from land to land;
Here at our sea-washed, sunset gates shall stand
A mighty woman with a torch

— Emma Lazarus',
        CURRENT_TIMESTAMP,
        datetime('now', '+1 year')
    );
-- +goose StatementEnd

-- +goose Down

DELETE FROM snippets
WHERE title IN (
    'The Tyger',
    'Hope Is the Thing with Feathers',
    'I Wandered Lonely as a Cloud',
    'Ozymandias',
    'A Psalm of Life',
    'The Raven',
    'A Red, Red Rose',
    'Sonnet 18',
    'Invictus',
    'The New Colossus'
);
