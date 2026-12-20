import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/meta/api.dart' as api;
import 'package:retrovibed/meta/device.typography.dart';

void main() {
  group('DaemonTypography.description', () {
    test('local device is labelled local library regardless of description', () {
      final daemon = api.Daemon(id: 'id-1', description: 'Alice Server', hostname: 'alice:9998');
      expect(DaemonTypography.description(daemon, isLocalDevice: (_) => true), 'local library');
    });

    test('uses description when present', () {
      final daemon = api.Daemon(id: 'id-1', description: 'Alice Server', hostname: 'alice:9998');
      expect(DaemonTypography.description(daemon, isLocalDevice: (_) => false), 'Alice Server');
    });

    test('falls back to hostname when description is empty', () {
      final daemon = api.Daemon(id: 'id-1', hostname: 'alice:9998');
      expect(DaemonTypography.description(daemon, isLocalDevice: (_) => false), 'alice:9998');
    });

    test('falls back to hostname when description is whitespace', () {
      final daemon = api.Daemon(id: 'id-1', description: '   ', hostname: 'alice:9998');
      expect(DaemonTypography.description(daemon, isLocalDevice: (_) => false), 'alice:9998');
    });

    test('falls back to id when description and hostname are blank', () {
      final daemon = api.Daemon(id: 'id-1', description: ' ', hostname: '');
      expect(DaemonTypography.description(daemon, isLocalDevice: (_) => false), 'id-1');
    });
  });
}
