import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart' as httptest;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/wireguard/api.dart' as api;

// shape of the body the daemon writes for GET /wireguard/.
String _searchBody(String connections) =>
    '{"next":{"limit":128},"items":[{'
    '"id":"00c7fc5e-8b90-46dd-8da8-81d144c77667",'
    '"created_at":"2026-12-27T22:17:53.415883Z",'
    '"updated_at":"2026-12-27T22:17:53.415883Z",'
    '"description":"example.conf",'
    '"port":51820,'
    '"maximum_connections":$connections,'
    '"dht":true'
    '}]}';

// runs the real client call, only the transport is replaced.
Future<api.WireguardSearchResponse> _search(String connections) => http.runWithClient(
  () => api.wireguard.get(api.wireguard.request(limit: 32)),
  () => httptest.MockClient((req) async {
    expect(req.method, 'GET');
    expect(req.url.path, '/wireguard/');
    return http.Response(_searchBody(connections), 200, headers: {'content-type': 'application/json'});
  }),
);

void main() {
  group('wireguard.get maximum_connections', () {
    test('small number', () async {
      final res = await _search('32');
      expect(res.items.single.maximumConnections, ds.Int64(32));
    });

    // Regression: unlimited is max uint64, the default for every new
    // configuration. the daemon encodes values beyond int64 as strings because
    // jsonDecode turns such numbers into a double, which protobuf rejects.
    test('max uint64 as a string', () async {
      final res = await _search('"18446744073709551615"');
      expect(res.items.single.maximumConnections, ds.Int64(-1));
      expect(res.items.single.maximumConnections.toStringUnsigned(), '18446744073709551615');
    });
  });
}
