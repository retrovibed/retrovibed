import 'dart:async';
import 'dart:io';
import 'dart:ui';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

void main() {
  group('ErrorTests.offline', () {
    test('detects connection refused (endpoint is down)', () {
      final obj = SocketException(
        'Connection refused',
        osError: OSError('Connection refused', 111),
      );
      expect(ds.errors.network.offline(obj), isTrue);
    });

    test('detects no route to host (endpoint does not exist)', () {
      final obj = SocketException(
        'No route to host',
        osError: OSError('No route to host', 113),
      );
      expect(ds.errors.network.offline(obj), isTrue);
    });

    test('detects invalid argument (daemon socket unreachable)', () {
      // matches the real-world crash: SocketException: Connection failed
      // (OS Error: Invalid argument, errno = 22), address = eg, port = 9998
      final obj = SocketException(
        'Connection failed',
        osError: OSError('Invalid argument', 22),
        address: InternetAddress('eg', type: InternetAddressType.unix),
        port: 9998,
      );
      expect(ds.errors.network.offline(obj), isTrue);
    });

    test('does not match unrelated os errors', () {
      final obj = SocketException(
        'Something else',
        osError: OSError('Something else', 1),
      );
      expect(ds.errors.network.offline(obj), isFalse);
    });

    test('does not match SocketException without osError', () {
      expect(ds.errors.network.offline(SocketException('no os error')), isFalse);
    });

    test('does not match non-SocketException errors', () {
      expect(ds.errors.network.offline(Exception('unrelated')), isFalse);
    });
  });

  group('ErrorTests.connectivity', () {
    test('detects HandshakeException', () {
      expect(ds.errors.network.connectivity(HandshakeException('tls failure')), isTrue);
    });

    test('does not match unrelated errors', () {
      expect(ds.errors.network.connectivity(Exception('unrelated')), isFalse);
    });
  });

  group('ErrorTests.dnsresolution', () {
    test('detects dns resolution failure', () {
      final obj = SocketException(
        'Failed host lookup',
        osError: OSError('nodename nor servname provided, or not known', -2),
      );
      expect(ds.errors.network.dnsresolution(obj), isTrue);
    });

    test('does not match connection refused', () {
      final obj = SocketException(
        'Connection refused',
        osError: OSError('Connection refused', 111),
      );
      expect(ds.errors.network.dnsresolution(obj), isFalse);
    });
  });

  group('ErrorTests.timeout', () {
    test('detects TimeoutException', () {
      expect(ds.errors.network.timeout(TimeoutException('timed out')), isTrue);
    });

    test('does not match unrelated errors', () {
      expect(ds.errors.network.timeout(Exception('unrelated')), isFalse);
    });
  });

  group('Error widget finite constraints', () {
    testWidgets('Error.zero renders as SizedBox in finite container', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        Container(width: 200, height: 100, child: ds.Cause.zero),
      );
      await tester.pumpAndSettle();

      expect(find.byType(SizedBox), findsWidgets);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error widget renders in finite container', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        Container(
          width: 200,
          height: 100,
          child: ds.errors.cause.text('test error'),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('test error'), findsOneWidget);
      expect(find.byType(MouseRegion), findsWidgets);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error widget expands to fill constrained parent', (
      WidgetTester tester,
    ) async {
      const width = 300.0;
      const height = 200.0;

      await tester.pumpApp(
        SizedBox(
          width: width,
          height: height,
          child: ds.errors.cause.text('test error'),
        ),
      );
      await tester.pumpAndSettle();

      final size = tester.getSize(find.byType(ds.Cause));
      expect(size.width, width);
      expect(size.height, height);
      expect(find.text('test error'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error widget expands to fill parent across resolutions', (
      WidgetTester tester,
    ) async {
      final entry = _resolutions.currentValue!;
      final physicalSize = entry.value;

      await tester.pumpApp(
        ds.errors.cause.text('test error'),
        physicalSize: physicalSize,
      );
      await tester.pumpAndSettle();

      final size = tester.getSize(find.byType(ds.Cause));
      expect(size.width, physicalSize.width);
      expect(size.height, physicalSize.height);
      expect(tester.takeException(), isNull);
    }, variant: _resolutions);
  });

  group('Error widget infinite constraints', () {
    testWidgets('Error widget renders in ListView (infinite vertical)', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        ListView(
          children: [
            ds.errors.cause.text('error 1'),
            ds.errors.cause.text('error 2'),
            ds.Cause.zero,
          ],
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('error 1'), findsOneWidget);
      expect(find.text('error 2'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error widget renders in Column (infinite vertical)', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SingleChildScrollView(
          child: Column(
            children: [ds.errors.cause.text('error in column'), ds.Cause.zero],
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('error in column'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error widget renders in Row (infinite horizontal)', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: Row(
            children: [ds.errors.cause.text('horizontal error'), ds.Cause.zero],
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('horizontal error'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  group('Error widget factory methods', () {
    testWidgets('Error.text creates error with text', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.text('factory text'),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('factory text'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error.unknown creates error with default message', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.unknown(Exception('test exception')),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('an unexpected problem has occurred'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error.unauthorized creates error with permission message', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.unauthorized(Exception('auth error')),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('you lack sufficient permissions'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error.maybeErr returns Error.zero for null', (
      WidgetTester tester,
    ) async {
      final result = ds.errors.cause.maybe(null);
      expect(result, equals(ds.Cause.zero));
    });

    testWidgets('Error.maybeErr returns Error for exceptions', (
      WidgetTester tester,
    ) async {
      final result = ds.errors.cause.maybe(Exception('test'));
      expect(result, isA<ds.Cause>());
      expect(result, isNot(equals(ds.Cause.zero)));
    });
  });

  group('Error widget with Boundary', () {
    testWidgets('Boundary displays error when cause is set', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        ds.errors.Boundary(
          Container(width: 200, height: 100, child: Text('normal content')),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('normal content'), findsOneWidget);

      final boundary = tester.state<ds.BoundaryState>(
        find.byType(ds.Boundary).last,
      );
      boundary.cause = ds.errors.cause.text('boundary error');

      await tester.pumpAndSettle();

      expect(find.text('boundary error'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  group('Error widget onTap', () {
    testWidgets('tapping error text triggers onTap', (
      WidgetTester tester,
    ) async {
      var tapped = false;

      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.text('tap me', onTap: () => tapped = true),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('tap me'));
      await tester.pumpAndSettle();

      expect(tapped, isTrue);
    });

    testWidgets('error text is selectable', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.text('select me', onTap: () {}),
        ),
      );
      await tester.pumpAndSettle();

      final gesture = await tester.createGesture(
        kind: PointerDeviceKind.mouse,
        pointer: 1,
      );
      await gesture.addPointer(
        location: tester.getCenter(find.text('select me')),
      );
      await tester.pump();

      expect(
        RendererBinding.instance.mouseTracker.debugDeviceActiveCursor(1),
        SystemMouseCursors.text,
      );
    });
  });

  group('Error widget long press', () {
    testWidgets('long press on error with cause shows dialog', (
      WidgetTester tester,
    ) async {
      final cause = Exception('something went wrong');

      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.unknown(cause),
        ),
      );
      await tester.pumpAndSettle();

      await tester.longPress(find.text('an unexpected problem has occurred'));
      await tester.pumpAndSettle();

      expect(find.text('Error Details'), findsOneWidget);
      expect(find.text(cause.toString()), findsOneWidget);
      expect(find.text('Close'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('long press dialog can be dismissed', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.unknown(Exception('dismiss me')),
        ),
      );
      await tester.pumpAndSettle();

      await tester.longPress(find.text('an unexpected problem has occurred'));
      await tester.pumpAndSettle();

      expect(find.text('Error Details'), findsOneWidget);

      await tester.tap(find.text('Close'));
      await tester.pumpAndSettle();

      expect(find.text('Error Details'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('dialog copy button copies diagnostic text to clipboard', (
      WidgetTester tester,
    ) async {
      final cause = Exception('copy me');
      String? copiedText;

      tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (
        call,
      ) async {
        if (call.method == 'Clipboard.setData') {
          copiedText = (call.arguments as Map)['text'] as String?;
        }
        return null;
      });
      addTearDown(
        () => tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
          SystemChannels.platform,
          null,
        ),
      );

      await tester.pumpApp(
        Scaffold(
          body: SizedBox(
            width: 200,
            height: 100,
            child: ds.errors.cause.unknown(cause),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.longPress(find.text('an unexpected problem has occurred'));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Copy'));
      await tester.pumpAndSettle();

      expect(copiedText, contains(cause.toString()));
      expect(find.text('Error details copied'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('long press on error without cause does nothing', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.text('no cause here'),
        ),
      );
      await tester.pumpAndSettle();

      await tester.longPress(find.text('no cause here'));
      await tester.pumpAndSettle();

      expect(find.text('Error Details'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('long press shows full cause string in dialog', (
      WidgetTester tester,
    ) async {
      final cause = Exception('detailed error message');

      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.Cause(
            cause: cause,
            child: const Text('user friendly message'),
            trace: StackTrace.current,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.longPress(find.text('user friendly message'));
      await tester.pumpAndSettle();

      expect(find.text(cause.toString()), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  group('Error widget rendering details', () {
    testWidgets('Error widget with custom color', (WidgetTester tester) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.text('colored error', color: Colors.blue),
        ),
      );
      await tester.pumpAndSettle();

      final container = tester.widget<Container>(
        find
            .descendant(
              of: find.byType(MouseRegion),
              matching: find.byType(Container),
            )
            .first,
      );

      final decoration = container.decoration as BoxDecoration;
      expect(decoration.color, Colors.blue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Error widget child is selectable', (
      WidgetTester tester,
    ) async {
      await tester.pumpApp(
        SizedBox(
          width: 200,
          height: 100,
          child: ds.errors.cause.text('selectable error'),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byType(SelectionArea), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });

  group('Errors.httpauto', () {
    for (final code in const [502, 503]) {
      testWidgets('$code renders soft service unavailable', (
        WidgetTester tester,
      ) async {
        final err = ds.errors.http.auto(http.Response('', code));
        expect(err.decoration.color, ds.errors.decorations.info.color);

        await tester.pumpApp(SizedBox(width: 300, height: 100, child: err));
        await tester.pumpAndSettle();

        expect(find.text('service unavailable, please try again shortly'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    for (final (code, message) in const [
      (402, 'this feature requires an upgraded plan'),
      (405, 'content not available with guest account'),
    ]) {
      testWidgets('$code renders soft info error', (WidgetTester tester) async {
        final resp = http.Response('', code);
        expect(httpx.ErrorsTest.httpauto(resp), isTrue);

        final err = ds.errors.http.auto(resp);
        expect(err.decoration.color, ds.errors.decorations.info.color);

        await tester.pumpApp(SizedBox(width: 300, height: 100, child: err));
        await tester.pumpAndSettle();

        expect(find.text(message), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    for (final code in const [400, 401, 402, 403, 404, 405, 409, 429, 502, 503, 504]) {
      testWidgets('$code from a streamed response is a known error', (WidgetTester tester) async {
        final resp = http.StreamedResponse(const Stream.empty(), code);
        expect(httpx.ErrorsTest.httpauto(resp), isTrue);

        await tester.pumpApp(SizedBox(width: 300, height: 100, child: ds.errors.http.auto(resp)));
        await tester.pumpAndSettle();

        expect(find.text('an unexpected problem has occurred'), findsNothing);
        expect(tester.takeException(), isNull);
      });
    }
  });
}
