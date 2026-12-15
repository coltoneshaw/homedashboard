/**
Sample content for the draft Movies screen: invented films, not real ones.
It is replaced by the movie library once that is connected.
*/

/**
The age word a parent reads at a glance.
*/
export type FilmRating = 'For everyone' | '7 and up' | 'Grown-ups';

/**
The drawing on a film's poster block.
*/
export type FilmPicture =
  | 'boat'
  | 'paw'
  | 'bike'
  | 'tractor'
  | 'train'
  | 'robot'
  | 'anchor'
  | 'flame'
  | 'rocket'
  | 'pancake'
  | 'shield'
  | 'moon';

/**
One film in the sample catalogue.
*/
export interface Film {
  id: string;
  title: string;
  rating: FilmRating;
  /**
  How long it runs, in words: "1 hr 32 min".
  */
  length: string;
  description: string;
  /**
  home: ready to watch now. new: just out, has to be asked for.
  */
  shelf: 'home' | 'new';
  picture: FilmPicture;
  tone: 'sun' | 'dark' | 'quiet' | 'plain';
}

/**
A film somebody asked for and what a parent said.
*/
export interface FilmRequest {
  /**
  The person who asked.
  */
  askedBy: number;
  status: 'waiting' | 'coming' | 'declined';
}

export const sampleFilms: readonly Film[] = [
  {
    id: 'f-biscuit',
    title: 'Captain Biscuit and the Moon Boat',
    rating: 'For everyone',
    length: '1 hr 28 min',
    description:
      'A small dog builds a boat out of a bathtub and sails it up to the moon to bring back the tide.',
    shelf: 'home',
    picture: 'boat',
    tone: 'sun',
  },
  {
    id: 'f-mice',
    title: 'The Lighthouse Mice',
    rating: 'For everyone',
    length: '1 hr 21 min',
    description:
      'Three mice keep the lamp burning through the biggest storm of the year, with only cheese and string.',
    shelf: 'home',
    picture: 'paw',
    tone: 'plain',
  },
  {
    id: 'f-pedal',
    title: 'Pedal Power Pals',
    rating: '7 and up',
    length: '1 hr 36 min',
    description:
      'Four friends fix up old bikes to win the town race and save the corner shop from closing.',
    shelf: 'home',
    picture: 'bike',
    tone: 'dark',
  },
  {
    id: 'f-tractor',
    title: "Grandpa's Flying Tractor",
    rating: 'For everyone',
    length: '1 hr 30 min',
    description:
      'Grandpa swears the tractor can fly. One windy morning, with the grandkids on board, it does.',
    shelf: 'home',
    picture: 'tractor',
    tone: 'quiet',
  },
  {
    id: 'f-owl',
    title: 'The Snowy Owl Express',
    rating: 'For everyone',
    length: '1 hr 25 min',
    description:
      'A night train run by owls carries one lost mitten all the way home before the snow melts.',
    shelf: 'home',
    picture: 'train',
    tone: 'sun',
  },
  {
    id: 'f-harbour',
    title: 'The Quiet Harbour',
    rating: 'Grown-ups',
    length: '2 hr 4 min',
    description:
      'A detective comes back to the fishing town she grew up in and finds nobody wants the truth told.',
    shelf: 'home',
    picture: 'anchor',
    tone: 'dark',
  },
  {
    id: 'f-dragon',
    title: 'A Dragon in Apartment 4',
    rating: 'For everyone',
    length: '1 hr 33 min',
    description:
      'The new neighbour upstairs keeps setting off the smoke alarm. He is very sorry. He is also a dragon.',
    shelf: 'new',
    picture: 'flame',
    tone: 'dark',
  },
  {
    id: 'f-otters',
    title: 'Otters in Orbit',
    rating: 'For everyone',
    length: '1 hr 27 min',
    description:
      'Two otters stow away on a rocket and have to learn to float, share and steer before it lands.',
    shelf: 'new',
    picture: 'rocket',
    tone: 'sun',
  },
  {
    id: 'f-pancake',
    title: 'The Great Pancake Race',
    rating: 'For everyone',
    length: '1 hr 19 min',
    description:
      'A whole village runs downhill flipping pancakes. Only one pancake can cross the line in one piece.',
    shelf: 'new',
    picture: 'pancake',
    tone: 'plain',
  },
  {
    id: 'f-rhubarb',
    title: 'Robot in the Rhubarb',
    rating: '7 and up',
    length: '1 hr 41 min',
    description:
      'A rusty robot wakes up in the vegetable patch and two sisters try to keep it secret from the whole street.',
    shelf: 'new',
    picture: 'robot',
    tone: 'quiet',
  },
  {
    id: 'f-marmalade',
    title: 'Marmalade the Brave',
    rating: '7 and up',
    length: '1 hr 44 min',
    description:
      'The smallest knight in the castle is sent to guard the kitchen, which is where the adventure starts.',
    shelf: 'new',
    picture: 'shield',
    tone: 'sun',
  },
  {
    id: 'f-hollow',
    title: 'Last Train to Winter Hollow',
    rating: 'Grown-ups',
    length: '2 hr 11 min',
    description:
      'Six strangers are snowed in at a mountain station, and one of them is not who the ticket says.',
    shelf: 'new',
    picture: 'moon',
    tone: 'dark',
  },
];

/**
The film picked for this Friday when the screen opens.
*/
export const sampleFridayPick = 'f-owl';

/**
Requests already made when the screen opens. Philip is waiting, Winston's is on its way.
*/
export const sampleRequests: Readonly<Record<string, FilmRequest>> = {
  'f-otters': { askedBy: 3, status: 'waiting' },
  'f-pancake': { askedBy: 4, status: 'coming' },
};
