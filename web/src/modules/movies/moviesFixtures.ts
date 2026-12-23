/**
Sample content for the draft Movies screen: real, well-known family films: titles, years and running times only.
No poster or studio art is kept here; each poster is a drawing.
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
    id: 'toy-story',
    title: 'Toy Story',
    rating: 'For everyone',
    length: '1 hr 21 min',
    description:
      "A boy's toys come alive when he leaves the room, and a new space ranger has to learn he is a toy.",
    shelf: 'home',
    picture: 'robot',
    tone: 'sun',
  },
  {
    id: 'finding-nemo',
    title: 'Finding Nemo',
    rating: 'For everyone',
    length: '1 hr 40 min',
    description:
      'A worried clownfish crosses the ocean to find his son, with help from a forgetful blue fish.',
    shelf: 'home',
    picture: 'anchor',
    tone: 'plain',
  },
  {
    id: 'lion-king',
    title: 'The Lion King',
    rating: 'For everyone',
    length: '1 hr 28 min',
    description:
      'A young lion runs from home after a terrible day and has to decide whether to come back.',
    shelf: 'home',
    picture: 'paw',
    tone: 'sun',
  },
  {
    id: 'moana',
    title: 'Moana',
    rating: '7 and up',
    length: '1 hr 47 min',
    description:
      "A chief's daughter sails past the reef to save her island, with a demigod who owes her a favor.",
    shelf: 'home',
    picture: 'boat',
    tone: 'quiet',
  },
  {
    id: 'incredibles',
    title: 'The Incredibles',
    rating: '7 and up',
    length: '1 hr 55 min',
    description:
      'A family of retired heroes hides in plain sight until a secret message calls them back.',
    shelf: 'home',
    picture: 'shield',
    tone: 'dark',
  },
  {
    id: 'jurassic-park',
    title: 'Jurassic Park',
    rating: 'Grown-ups',
    length: '2 hr 7 min',
    description: 'A theme park of cloned dinosaurs loses power on its opening weekend.',
    shelf: 'home',
    picture: 'flame',
    tone: 'dark',
  },
  {
    id: 'monsters-inc',
    title: 'Monsters, Inc.',
    rating: 'For everyone',
    length: '1 hr 32 min',
    description: "Monsters run on children's screams, until one small girl walks into their world.",
    shelf: 'new',
    picture: 'moon',
    tone: 'dark',
  },
  {
    id: 'totoro',
    title: 'My Neighbor Totoro',
    rating: 'For everyone',
    length: '1 hr 26 min',
    description: 'Two sisters move to the countryside and meet the gentle spirit of the forest.',
    shelf: 'new',
    picture: 'tractor',
    tone: 'quiet',
  },
  {
    id: 'paddington',
    title: 'Paddington',
    rating: '7 and up',
    length: '1 hr 35 min',
    description:
      'A bear from Peru arrives in London with a hat, a suitcase and a love of marmalade.',
    shelf: 'new',
    picture: 'pancake',
    tone: 'plain',
  },
  {
    id: 'spirited-away',
    title: 'Spirited Away',
    rating: '7 and up',
    length: '2 hr 5 min',
    description: 'A girl wanders into a bathhouse for spirits and has to work to free her parents.',
    shelf: 'new',
    picture: 'train',
    tone: 'sun',
  },
  {
    id: 'top-gun-maverick',
    title: 'Top Gun: Maverick',
    rating: 'Grown-ups',
    length: '2 hr 10 min',
    description: 'A veteran pilot trains a team of young flyers for one impossible mission.',
    shelf: 'new',
    picture: 'rocket',
    tone: 'dark',
  },
  {
    id: 'dark-knight',
    title: 'The Dark Knight',
    rating: 'Grown-ups',
    length: '2 hr 32 min',
    description:
      'Batman faces a villain who wants to show that the whole city can be made to break.',
    shelf: 'new',
    picture: 'bike',
    tone: 'dark',
  },
];

/**
The film picked for this Friday when the screen opens.
*/
export const sampleFridayPick = 'toy-story';

/**
Requests already made when the screen opens. Fi is waiting, Wren's is on its way.
*/
export const sampleRequests: Readonly<Record<string, FilmRequest>> = {
  'spirited-away': { askedBy: 3, status: 'waiting' },
  paddington: { askedBy: 4, status: 'coming' },
};
