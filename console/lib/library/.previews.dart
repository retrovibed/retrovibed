import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/media.dart' as media;
import 'known.media.card.dart';
import 'known.media.dropdown.dart';
import 'api.dart' as api;
import 'api.scope.dart';
import 'api.dev.dart' as apifake;
import 'package:retrovibed/httpx.dart' as httpx;

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

// real tmdb metadata for Altered Carbon (tv/68421) so the card renders with an actual poster.
final alteredcarbon = api.Known(
  id: "68421",
  uid: uuidx.withSuffix(68421),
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

// what the identify previews can select, every entry is resolvable by its uid.
final _catalogue = [
  alteredcarbon,
  ...List.generate(3, (i) => apifake.known.zero()..uid = uuidx.withSuffix(i + 1)),
];

Future<api.KnownSearchResponse> _search(api.KnownSearchRequest req, {List<httpx.Option> options = const []}) {
  return Future.value(api.KnownSearchResponse(next: req, items: _catalogue));
}

Future<api.KnownLookupResponse> _get(String id, {String? host, List<httpx.Option> options = const []}) {
  return Future.value(api.KnownLookupResponse(known: _catalogue.firstWhere((v) => v.uid == id)));
}

// the card of a file, tap it to open the identify modal the way the library grid does.
Widget _identify(String filename, {String? knownMediaId}) {
  return SizedBox(
    height: 800,
    child: ds.Node(
      // loosens the height, otherwise the card stretches to fill the box.
      Center(
        child: ds.Cached<media.Media>(
          initial: media.Media(description: filename, knownMediaId: knownMediaId ?? uuidx.min()),
          builder: (context, current, set) => KnownMediaCard.auto(
            context,
            current,
            // the default key doesn't change with the selection.
            key: ValueKey(current.knownMediaId),
            icon: const Icon(Icons.search),
            onTap: KnownMediaDropdown.modal(
              context,
              current,
              mimetype: mimex.video,
              autosearch: true,
              onChange: set,
            ),
            constraints: BoxConstraints.tight(const Size(256, 384)),
          ),
        ),
      ),
    ),
  );
}

// the dropdown prefilled by GET /k/match for a file name.
@Preview(name: 'Known Media Match', wrapper: wrapper)
Widget matched() {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeLibrary.fake(
      media.ScopeMedia.fake(_identify("Altered.Carbon.S01E01.1080p.WEB.x264.mkv")),
      known: APIKnown.fake(
        match: (req, {options = const []}) => Future.value(api.KnownMatchResponse(known: alteredcarbon)),
        search: _search,
        get: _get,
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// media that already has an identity, the menu removes it.
@Preview(name: 'Known Media Match - identified', wrapper: wrapper)
Widget identified() {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeLibrary.fake(
      media.ScopeMedia.fake(
        _identify("Altered.Carbon.S01E01.1080p.WEB.x264.mkv", knownMediaId: alteredcarbon.uid),
      ),
      known: APIKnown.fake(search: _search, get: _get),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// without a match the search bar is shown with the results loaded.
@Preview(name: 'Known Media Match - none', wrapper: wrapper)
Widget unmatched() {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeLibrary.fake(
      media.ScopeMedia.fake(_identify("unidentifiable.file.name.mkv")),
      known: APIKnown.fake(search: _search, get: _get),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// a failed match falls back to the search, which shows the error when it fails as well.
@Preview(name: 'Known Media Match - failure', wrapper: wrapper)
Widget matchfailure() {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeLibrary.fake(
      media.ScopeMedia.fake(_identify("Altered.Carbon.S01E02.1080p.WEB.x264.mkv")),
      known: APIKnown.fake(
        match: (req, {options = const []}) => Future.error(http.Response('bad gateway', 502)),
        search: (req, {options = const []}) => Future.error(http.Response('bad gateway', 502)),
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}
