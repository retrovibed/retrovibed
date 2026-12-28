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
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'content.display.dart';
import 'list.display.dart';
import 'api.dart';
import 'api.dev.dart' as apifake;
import 'api.scope.dart';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

// the list as it appears to an account that owns some communities (management rows) and
// is subscribed to others (subscriber rows).
@Preview(name: 'Community List - owned and subscribed', wrapper: wrapper)
Widget mixed() {
  final me = faker.guid.guid();
  final session = authn.Session(token: 'fake-token', account: authn.Account(id: me));
  const genres = '00042014-0010-0692-0c00-00000400a008'; // news and news.business
  final items = [
    apifake.data.community(accountId: me)..genres = genres,
    apifake.data.community(accountId: faker.guid.guid(), subscribed: true)..genres = genres,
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
          search: (req, {options = const []}) =>
              Future.value(CommunitySearchResponse(next: req, items: items)),
        ),
        Material(child: SizedBox(height: 600, child: ListDisplay())),
      ),
    ),
    current: (context, {host}) => meta.authz.fake(),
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
