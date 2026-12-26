import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:retrovibed/mimex.dart' as mimex;
import 'known.media.card.dart';
import 'api.dart' as api;

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

// real tmdb metadata for Altered Carbon (tv/68421) so the card renders with an actual poster.
final alteredcarbon = api.Known(
  id: "68421",
  source: "tmdb",
  description: "Altered Carbon",
  summary:
      "After 250 years on ice, a prisoner returns to life in a new body with one chance to win his freedom: by solving a mind-bending murder.",
  image: "https://image.tmdb.org/t/p/original/AisK4uFsnwwmMkSynFpNl0VeGR.jpg",
  released: "2018-02-02T00:00:00Z",
  mimetype: mimex.video,
  rating: 7.5,
  sourceUrl: "https://www.themoviedb.org/tv/68421-altered-carbon",
);

// hover to reveal the summary overlay.
@Preview(name: 'Known Media Card', wrapper: wrapper)
Widget card() {
  return Center(
    child: KnownMediaCard(alteredcarbon, constraints: BoxConstraints.tightFor(width: 256)),
  );
}

@Preview(name: 'Known Media Card - highlighted', wrapper: wrapper)
Widget highlighted() {
  return Center(
    child: KnownMediaCard(alteredcarbon, highlighted: true, constraints: BoxConstraints.tightFor(width: 256)),
  );
}
