import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as path;
import 'package:retrovibed/caching.dart' as caching;
import 'package:retrovibed/downloads/autopeers.dart';

void main() {
  late Directory tmp;
  late caching.Dir cache;

  setUpAll(() {
    // the autopeers cache binds to the global cache dir on first use, so point it at a temp dir first.
    tmp = Directory.systemTemp.createTempSync('autopeers_test_');
    caching.setglobal(caching.DirsWellKnown(cache: tmp.path));
    cache = caching.newFSCache(path.join(tmp.path, 'autopeers'));
  });

  tearDownAll(() {
    if (tmp.existsSync()) tmp.deleteSync(recursive: true);
  });

  group('autopeers', () {
    test('returns the cached peers while the entry has not expired', () async {
      cache.write<Map<String, dynamic>>(autopeer, <String, dynamic>{
        'expires': DateTime.now().add(const Duration(minutes: 5)).toIso8601String(),
        'peers': <String>['192.0.2.1:10000'],
      });

      expect(await autopeers(), equals(<String>['192.0.2.1:10000']));
    });

    test('returns every cached peer, including bracketed ipv6 addresses', () async {
      cache.write<Map<String, dynamic>>(autopeer, <String, dynamic>{
        'expires': DateTime.now().add(const Duration(minutes: 5)).toIso8601String(),
        'peers': <String>['192.0.2.1:10000', '[2001:db8::1]:10000'],
      });

      expect(await autopeers(), equals(<String>['192.0.2.1:10000', '[2001:db8::1]:10000']));
    });
  });
}
