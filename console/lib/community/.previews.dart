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
import 'api.dev.dart' as apifake;
import 'api.scope.dart';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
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
