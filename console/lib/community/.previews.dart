import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:faker/faker.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/media/api.dev.dart' as fakemedia;
import 'package:retrovibed/library/api.scope.dart';
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'community.detail.dart';
import 'content.display.dart';
import 'list.display.dart';
import 'api.dart';
import 'api.dev.dart' as apifake;
import 'api.scope.dart';
import 'publish.confirmation.dart';
import 'publish.container.dart';
import 'publish.item.dart';

// the image of npr's news now feed.
const _poster =
    'https://media.npr.org/assets/img/2023/01/24/npr-news-now_tile_sq-2334a5fd44563fa94cdcdb27384b0f05987c2d15.jpg?s=1400&c=66&f=jpg';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

// the list as it appears to an account that owns some communities (management rows) and
// is subscribed to others (subscriber rows).
@Preview(name: 'Community List - owned and subscribed', wrapper: wrapper)
Widget mixed() {
  final me = faker.guid.guid();
  final session = authn.Session(
    token: 'fake-token',
    account: authn.Account(id: me),
  );
  const genres = '00042014-0010-0692-0c00-00000400a008'; // news and news.business
  final items = [
    apifake.data.community(accountId: me)
      ..genres = genres
      ..posterUrl = _poster,
    apifake.data.community(accountId: faker.guid.guid(), subscribed: true)
      ..genres = genres
      ..posterUrl = _poster,
    apifake.data.community(accountId: me),
    apifake.data.community(accountId: faker.guid.guid(), subscribed: true),
    apifake.data.community(accountId: faker.guid.guid()),
    apifake.data.community(accountId: me, hidden: true),
  ];

  return authn.AuthzCache<authn.AuthzMeta>(
    authn.SessionData(
      view: authn.SessionView(() => session, () => Future.value(session), (_) {}),
      child: ScopeCommunity.fake(
        communities: APICommunities.fake(
          search: (req, {options = const []}) => Future.value(CommunitySearchResponse(next: req, items: items)),
        ),
        Material(child: SizedBox(height: 600, child: ListDisplay())),
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// without a network the poster is blank.
@Preview(name: 'Community Detail - poster', wrapper: wrapper)
Widget poster() {
  return CommunityDetail(
    community: apifake.data.community()
      ..description = 'NPR News Now'
      ..url = 'https://feeds.npr.org/500005/podcast.xml'
      ..genres = '00042014-0010-0692-0c00-00000400a008'
      ..posterUrl = _poster,
  );
}

@Preview(name: 'Community Content Display')
Widget recent() {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeCommunity.fake(CommunityContentDisplay(community: apifake.data.community())),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// press download on a row to see the failure snackbar.
@Preview(name: 'Community Content Display - download fails (server error)')
Widget downloadServerError() {
  return authn.AuthzCache<authn.AuthzMeta>(
    media.ScopeMedia.fake(
      discovered: media.APIDiscovered.fake(
        magnet: (req, {options = const []}) => Future.error(http.Response('boom', 500)),
      ),
      Scaffold(
        body: DownloadingScope(
          ScopeCommunity.fake(CommunityContentDisplay(community: apifake.data.community())),
        ),
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

@Preview(name: 'Community Content Display - download fails (rate limited)')
Widget downloadRateLimited() {
  return authn.AuthzCache<authn.AuthzMeta>(
    media.ScopeMedia.fake(
      discovered: media.APIDiscovered.fake(
        magnet: (req, {options = const []}) => Future.error(http.Response('slow down', 429)),
      ),
      Scaffold(
        body: DownloadingScope(
          ScopeCommunity.fake(CommunityContentDisplay(community: apifake.data.community())),
        ),
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// content rows with the download button, a download scope and faked media api behind it.
@Preview(name: 'Community Content Display - download')
Widget download() {
  return authn.AuthzCache<authn.AuthzMeta>(
    media.ScopeMedia.fake(
      DownloadingScope(
        ScopeCommunity.fake(CommunityContentDisplay(community: apifake.data.community())),
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

media.Media _video(int id, String description) => fakemedia.data.media(id: uuidx.withSuffix(id))
  ..description = description
  ..mimetype = 'video/mp4';

// everything the publish flow talks to is faked, content takes a few seconds to upload once published.
Widget _publishing(Widget child, {List<httpx.UploadProgress> uploads = const [], APIPublishing? publishing}) {
  final library = [
    _video(1, 'episode.1.mp4'),
    _video(2, 'episode.2.mp4'),
    _video(3, 'episode.3.mp4'),
    fakemedia.data.media(id: uuidx.withSuffix(4))
      ..description = 'interview.mp3'
      ..mimetype = 'audio/mpeg',
  ];
  final accepted = <PublishedContent, DateTime>{};

  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeLibrary.fake(
      media.ScopeMedia.fake(
        media: media.APIMedia.fake(
          search: (req, {host, options = const []}) =>
              Future.value(media.MediaSearchResponse(next: req, items: library)),
          upload: (mkreq) => Future.delayed(
            const Duration(seconds: 2),
            () =>
                media.MediaUploadResponse(media: _video(faker.randomGenerator.integer(999, min: 100), 'uploaded.mp4')),
          ),
        ),
        ScopeCommunity.fake(
          publishing:
              publishing ??
              APIPublishing.fake(
                publish: (cid, req, {options = const []}) {
                  final created = apifake.data.content(communityId: cid)
                    ..libraryId = req.publishedContent.libraryId
                    ..publishedAt = timex.formatISO8601(timex.inf);
                  accepted[created] = DateTime.now().add(const Duration(seconds: 8));
                  return Future.value(PublishContentResponse(publishedContent: created));
                },
                search: (id, {options = const [], req}) => Future.value(
                  PublishedContentSearchResponse(
                    next: req,
                    items: req?.hasFailed() ?? false
                        ? []
                        : accepted.entries.where((e) => e.value.isAfter(DateTime.now())).map((e) => e.key),
                  ),
                ),
              ),
          meta.UploadScope(
            initial: uploads,
            Material(child: SizedBox(height: 600, child: child)),
          ),
        ),
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// select content, describe it, then publish. drop files onto the list to upload them.
@Preview(name: 'Publish Content')
Widget publish() {
  return _publishing(
    PublishContainer(community: apifake.data.community(), onPublished: () {}, onCancel: () {}),
  );
}

// files being added to the library while selecting what to publish.
@Preview(name: 'Publish Content - uploading files')
Widget publishUploading() {
  return _publishing(
    uploads: [
      (uuidx.withSuffix(11), 'episode.4.mp4', 'video/mp4', 25, 100, () {}),
      (uuidx.withSuffix(12), 'episode.5.mp4', 'video/mp4', 80, 100, () {}),
      (uuidx.withSuffix(13), 'unknown.size.mp4', 'video/mp4', 10, httpx.unknownFileSize, () {}),
    ],
    PublishContainer(community: apifake.data.community(), onPublished: () {}, onCancel: () {}),
  );
}

// an item in each of the states it can have once publishing has started.
@Preview(name: 'Publish Content - progress')
Widget publishProgress() {
  final community = apifake.data.community();
  final uploading = apifake.data.content(communityId: community.id)..publishedAt = timex.formatISO8601(timex.inf);

  return _publishing(
    // never finishes uploading.
    publishing: APIPublishing.fake(
      search: (id, {options = const [], req}) => Future.value(
        PublishedContentSearchResponse(next: req, items: req?.hasFailed() ?? false ? [] : [uploading]),
      ),
    ),
    PublishConfirmation(
      community: community,
      onPublished: () {},
      items: [
        PublishItem(_video(1, 'completed.mp4'))
          ..published = apifake.data.content(communityId: community.id)
          ..status = PublishStatus.completed,
        PublishItem(_video(2, 'uploading.mp4'))
          ..published = uploading
          ..status = PublishStatus.uploading,
        PublishItem(_video(3, 'failed.mp4'))..status = PublishStatus.failed,
      ],
    ),
  );
}
