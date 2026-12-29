import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart';
import 'api.dev.dart' as apifake;
import 'api.scope.dart';
import 'list.dart';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

// bounded height, the drop well and rows expand to fill the space available.
Widget _list(APIWireguard api) {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeWireguard.fake(
      Material(child: SizedBox(height: 400, child: ListDisplay())),
      wireguard: api,
    ),
    current: (context, {host}) => meta.authz.fake(),
  );
}

// a peer for each network ring.
Future<WireguardSearchResponse> _peers(WireguardSearchRequest req) {
  return Future.value(
    WireguardSearchResponse(
      next: req,
      items: WireguardNettype.values.map(
        (n) => apifake.data.wireguard(id: uuidx.withSuffix(n.value + 1))..nettype = n.value,
      ),
    ),
  );
}

@Preview(name: 'Wireguard List', wrapper: wrapper)
Widget populated() {
  return _list(APIWireguard.fake(get: _peers));
}

// the initial request never completes.
@Preview(name: 'Wireguard List - loading', wrapper: wrapper)
Widget loading() {
  return _list(APIWireguard.fake(get: apifake.wireguard.loading(Completer<WireguardSearchResponse>().future)));
}

// loading for a few seconds, then the peers.
@Preview(name: 'Wireguard List - loading then peers', wrapper: wrapper)
Widget loadingPeers() {
  return _list(
    APIWireguard.fake(get: (req) => Future.delayed(const Duration(seconds: 5), () => _peers(req))),
  );
}

// loading for a few seconds, then the drop well.
@Preview(name: 'Wireguard List - loading then empty', wrapper: wrapper)
Widget loadingEmpty() {
  return _list(
    APIWireguard.fake(
      get: (req) => Future.delayed(const Duration(seconds: 5), () => apifake.wireguard.empty(req)),
    ),
  );
}

// add a configuration file to see loading in place of the existing peers.
@Preview(name: 'Wireguard List - slow upload', wrapper: wrapper)
Widget uploading() {
  return _list(
    APIWireguard.fake(
      get: _peers,
      upload: (mkreq) => Future.delayed(const Duration(seconds: 5), () => apifake.wireguard.upload(mkreq)),
    ),
  );
}

@Preview(name: 'Wireguard List - empty', wrapper: wrapper)
Widget empty() {
  return _list(const APIWireguard.fake(get: apifake.wireguard.empty));
}

@Preview(name: 'Wireguard List - server error', wrapper: wrapper)
Widget failure() {
  return _list(APIWireguard.fake(get: apifake.wireguard.failure(http.Response('boom', 500))));
}

@Preview(name: 'Wireguard List - permission error', wrapper: wrapper)
Widget unauthorized() {
  return _list(APIWireguard.fake(get: apifake.wireguard.failure(http.Response('unauthorized', 401))));
}
