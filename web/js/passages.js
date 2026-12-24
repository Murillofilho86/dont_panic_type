// Built-in practice passages (SPEC 1.3 and 1.4). Plain ASCII, one paragraph each.

export const LEVELS = { beginner: 'Beginner', intermediate: 'Intermediate', advanced: 'Advanced' };

export const PASSAGES = {
  beginner: [
    {
      title: 'Morning walk',
      body: 'I like to walk in the morning. The air is cool and the street is quiet. A man opens his small shop. He says hello and I wave back. My dog runs ahead of me. She wants to see the park. We sit on a bench for a while. Then we go home and eat. It is a good way to start the day.',
    },
    {
      title: 'A new job',
      body: 'Today is my first day at a new job. I get up early and make some tea. The bus is on time. My team is kind and helps me a lot. They show me my desk and give me a key. I read some notes and ask a few questions. At noon we have lunch. I feel happy when the day is done.',
    },
    {
      title: 'Rainy evening',
      body: 'The rain starts just before dark. I close the window and turn on a light. There is soup on the stove. My friend calls me to talk about her trip. She saw the sea and a tall old tree. I tell her about my week. We laugh a lot. Later I read in bed. I fall asleep to the sound of water.',
    },
  ],
  intermediate: [
    {
      title: 'The community garden',
      body: "Last spring, our neighbors turned an empty lot into a garden. At first, nobody knew what would grow there, because the soil was dry and full of stones. We spent three weekends clearing it, and then a retired teacher showed us how to prepare the beds. She explained that patience matters more than expensive tools. By summer, we had tomatoes, beans, and more mint than anyone could use. The harvest was nice, but the best part was meeting people I had passed for years without saying a word. Now we share recipes, borrow ladders, and look after each other's plants when someone is away. A small piece of land changed the whole street.",
    },
    {
      title: 'Learning to cook',
      body: "When I moved into my own apartment, I could barely boil an egg. I lived on sandwiches for a month, until my budget and my stomach both complained. So I picked one simple dish, a vegetable stew, and made it every Sunday. The first attempt was bland, and the second was far too salty. Slowly, I learned to taste as I went, to keep the heat low, and to clean while things were simmering. These days, friends ask me to host dinner. I am not a great cook, but I am a calm one, and that turns out to be most of the job. Practice did what recipes alone could not.",
    },
    {
      title: 'Working from home',
      body: "Working from home sounds easy, until the line between the office and the kitchen disappears. During my first weeks, I answered messages late at night, skipped lunch, and forgot to stretch my legs. A colleague suggested a small ritual, and it helped more than I expected. Before I start, I walk around the block, as if I were commuting. When I finish, I close the laptop, put it in a drawer, and walk again. In between, I write a short list of what really needs to be done. The list is rarely perfect, but it keeps me honest, and it lets me enjoy the evening without guilt.",
    },
  ],
  advanced: [
    {
      title: 'The lighthouse log',
      body: 'For 27 years, the keeper of a remote lighthouse recorded everything in a leather-bound log: wind speed, visibility, passing vessels (there were 4,132 of them), and the occasional peculiarity. His entries were meticulous; his handwriting, unfortunately, was not. When historians finally transcribed the volumes, they discovered far more than meteorology. One page reads, "Fog since dawn. Heard singing from the northern rocks; probably seals, possibly loneliness." Another describes an extraordinary storm that shattered 3 windows and flooded the storeroom (he salvaged the coffee first). What makes the log remarkable is not drama but consistency: day after day, he observed, measured, and wrote. Scientists have since used his figures to reconstruct decades of coastal weather; poets prefer the marginal notes. "I am not certain anyone will read this," he admitted in 1911, "but the sea deserves a witness, and I happen to be available." It is difficult to imagine a better job description, or a more modest one. The final entry, dated 30 June, simply says that the lamp was trimmed, the stairs were swept, and the horizon was clear.',
    },
    {
      title: 'The postmortem',
      body: 'At 02:47 on a Tuesday, the payment service stopped responding; within 9 minutes, the on-call engineer had declared an incident. The initial hypothesis (a faulty deployment) seemed plausible, yet rolling back changed nothing. "Check the certificates," someone suggested, half joking. That was precisely the problem: an internal certificate had expired at midnight, but cached connections concealed the failure for nearly 3 hours. Restoring service took 14 minutes; understanding why nobody noticed took considerably longer. The reminder had been sent to a mailing list that was retired in 2021 (an awkward discovery for everyone involved). The team resisted the temptation to assign blame; instead, they listed 6 concrete actions, assigned an owner to each, and set realistic deadlines. Within 2 weeks, most of the work was finished. Certificates now renew automatically, alerts fire 30 days before expiry, and the dashboard displays the remaining time prominently. "An outage is an expensive lesson," the lead remarked, "so we might as well learn all of it." Nobody argued, although several people quietly checked their other reminders that afternoon.',
    },
    {
      title: 'The map collector',
      body: 'My grandmother collected maps: 86 of them, ranging from a crumbling survey of river deltas to a glossy tourist plan (with coffee stains) of a city she never visited. She insisted that every map was an argument. "Somebody decided what to include," she would say, "and somebody else was left out." As a child, I considered this an eccentric opinion; as an adult, I find it remarkably precise. A road atlas exaggerates highways; a subway diagram sacrifices geography for clarity; a property register cares about boundaries and ignores the birds that cross them. None of these is dishonest. Each one answers a particular question, and trouble begins when we ask it a different one. Before she died, she gave me her favorite: a hand-drawn chart of our village from 1958, annotated in purple ink. It shows the bakery, the pharmacy, the old stone bridge, and 2 wells that no longer exist. In the corner, barely legible, she had added a note: "Accurate enough to find your way home; verify everything else."',
    },
  ],
};

// The weekly checks: one fixed text per level, with every letter. They are only for
// measuring, so pickPassage does not know them.
export const CHECKS = {
  beginner: 'My sister Zoe has a small farm near the lake. She gets up at six and feeds the hens. The brown fox comes by the gate but it never gets in. We just look at it and laugh. Later we fix the old fence and pick some plums. The sun is warm and the work is quick. I always sleep very well after a day there.',
  intermediate: "When our office moved to a quiet street by the river, nobody expected the change to matter. The rooms were bigger, the light was better, and the coffee was exactly as bad as before. Still, something was different. People began to walk together at noon, first two or three of them, then half the team. We talked about projects, children, jazz concerts, and the best way to fix a bicycle. By the end of the summer, we were solving problems faster, although nobody had asked us to. I don't think the building deserves the credit. We simply had a reason to leave our desks, and the river gave us a place to go.",
  advanced: 'In 1998, a small observatory in the hills began an odd experiment: every clear night, at exactly 21:30, someone would photograph the same patch of sky. The equipment was modest (a second-hand telescope and a borrowed camera), and the budget was worse; yet the routine survived 3 directors, 2 floods, and 1 memorable invasion of goats. "It looks like nothing is happening," a visiting journalist complained, after 40 minutes of silence. "That is the point," the astronomer replied. "You need 6,000 quiet nights to recognize the strange one." It arrived on a Thursday in 2014; a faint star, previously unremarkable, had brightened by 12% within a week. Larger institutions noticed it too, of course, but they had only pointed their instruments at it afterwards; the small observatory could show what the star had been doing for 16 years. The lesson is easy to admire and hard to follow. Most of us measure something when it is already interesting, which is too late; patience, however dull it looks, is what gives a number its meaning.',
};

// The weekly check of a level, ready to be practised.
export const checkItem = (level) => ({ kind: 'check', level, title: `${LEVELS[level]}: Weekly check`, body: CHECKS[level] });

// A random passage of the level, different from the previous one.
export function pickPassage(level, previousTitle = '', random = Math.random) {
  const choices = PASSAGES[level].filter((passage) => passage.title !== previousTitle);
  return choices[Math.floor(random() * choices.length)];
}
