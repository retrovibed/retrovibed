import 'dart:async';
import 'dart:io';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/authn/endpoint.dart' show EndpointContext;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta/api.dart' as api;
import 'package:retrovibed/meta/api.scope.dart';
import 'package:retrovibed/meta/device.auto.dart';
import 'package:retrovibed/meta/device.typography.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('EndpointAuto', () {
    testWidgets('attempts the latest daemon on init', (
      WidgetTester tester,
    ) async {
      bool latestCalled = false;
      Future<api.DaemonLookupResponse> mockLatest() async {
        latestCalled = true;
        return api.DaemonLookupResponse(
          daemon: api.Daemon(hostname: 'localhost:9998'),
        );
      }

      Future<api.Daemon> mockConnectable(api.Daemon d) async => d;

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const SizedBox(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );

      await tester.pumpAndSettle();

      expect(latestCalled, true);
    });

    testWidgets('exposes the resolved daemon to descendants through context.endpoint', (
      WidgetTester tester,
    ) async {
      Future<api.DaemonLookupResponse> mockLatest() async {
        return api.DaemonLookupResponse(
          daemon: api.Daemon(hostname: 'localhost:9998'),
        );
      }

      Future<api.Daemon> mockConnectable(api.Daemon d) async => d;

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const SizedBox(key: ValueKey('child')),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );

      await tester.pumpAndSettle();

      // read at call time, the way DownloadingScope does, once the daemon is resolved.
      final context = tester.element(find.byKey(const ValueKey('child')));
      expect(context.endpoint.current.hostname, 'localhost:9998');
    });

    testWidgets('defaults to the local daemon on non-retryable exception', (
      WidgetTester tester,
    ) async {
      Future<api.DaemonLookupResponse> mockLatest() async {
        throw Exception('some generic error');
      }

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const Placeholder(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest),
        ),
      );

      await tester.pumpAndSettle();

      expect(find.byType(Placeholder), findsOneWidget);
    });

    testWidgets('shows conflict error on http 409', (
      WidgetTester tester,
    ) async {
      Future<api.DaemonLookupResponse> mockLatest() async {
        throw http.Response('', 409);
      }

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const SizedBox(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.text("you've not yet been approved to access this library"),
        findsOneWidget,
      );
    });

    testWidgets('shows forbidden error on http 403', (
      WidgetTester tester,
    ) async {
      Future<api.DaemonLookupResponse> mockLatest() async {
        throw http.Response('', 403);
      }

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const SizedBox(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.text(
          "you've attempted to access a service you havent been granted access to yet.",
        ),
        findsOneWidget,
      );
    });

    testWidgets('handles successful daemon connection', (
      WidgetTester tester,
    ) async {
      final daemon = api.Daemon(hostname: 'localhost:8080');
      Future<api.DaemonLookupResponse> mockLatest() async => api.DaemonLookupResponse(daemon: daemon);
      Future<api.Daemon> mockConnectable(api.Daemon d) async => d;

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const Placeholder(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );

      await tester.pumpAndSettle();

      expect(find.byType(Placeholder), findsOneWidget);
    });

    testWidgets('retries latest on ClientException and connects', (
      WidgetTester tester,
    ) async {
      int attempts = 0;
      final daemon = api.Daemon(hostname: 'localhost:9998');

      Future<api.DaemonLookupResponse> mockLatest() async {
        attempts++;
        if (attempts == 1) {
          throw http.ClientException(
            'Connection refused',
            Uri.https('localhost:9998', '/meta/d/latest'),
          );
        }
        return api.DaemonLookupResponse(daemon: daemon);
      }

      Future<api.Daemon> mockConnectable(api.Daemon d) async => d;

      await tester.pumpApp(
        ScopeMeta.fake(
          ds.loading.Pending(
            EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const Placeholder(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );
      await tester.pumpAndSettle();

      expect(attempts, equals(2));
      expect(find.byType(Placeholder), findsOneWidget);
    });

    testWidgets(
      'defaults to the local daemon when no daemon exists (404 on latest and create)',
      (WidgetTester tester) async {
        Future<api.DaemonLookupResponse> mockLatest() async {
          throw http.Response('', 404);
        }

        Future<api.DaemonCreateResponse> mockCreate(
          api.DaemonCreateRequest r,
        ) async {
          throw http.Response('', 404);
        }

        await tester.pumpApp(
          ScopeMeta.fake(
            ds.loading.Pending(
              EndpointAuto(
                backoff: httpx.Backoff.constant(Duration.zero),
                const Placeholder(),
              ),
            ),
            daemons: APIDaemons.fake(latest: mockLatest, create: mockCreate),
          ),
        );

        await tester.pumpAndSettle();

        expect(find.byType(Placeholder), findsOneWidget);
      },
    );

    testWidgets('shows unauthorized error when connectable returns 401', (
      WidgetTester tester,
    ) async {
      final daemon = api.Daemon(hostname: 'localhost:9998');
      Future<api.DaemonLookupResponse> mockLatest() async => api.DaemonLookupResponse(daemon: daemon);
      Future<api.Daemon> mockConnectable(api.Daemon d) async {
        throw http.Response('', 401);
      }

      await tester.pumpApp(
        ScopeMeta.fake(
          ds.loading.Pending(
            EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const SizedBox(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );

      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(
        find.text(
          "you've attempted to access a system you havent been granted access to yet.",
        ),
        findsOneWidget,
      );
    });

    testWidgets('retries latest on MissingTokenError and connects', (
      WidgetTester tester,
    ) async {
      int attempts = 0;
      final daemon = api.Daemon(hostname: 'localhost:9998');

      Future<api.DaemonLookupResponse> mockLatest() async {
        attempts++;
        if (attempts == 1) throw const httpx.MissingTokenError();
        return api.DaemonLookupResponse(daemon: daemon);
      }

      Future<api.Daemon> mockConnectable(api.Daemon d) async => d;

      await tester.pumpApp(
        ScopeMeta.fake(
          ds.loading.Pending(
            EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const Placeholder(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );

      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(attempts, equals(2));
      expect(find.byType(Placeholder), findsOneWidget);
    });

    testWidgets('defaults to the local daemon when connectable throws MissingTokenError', (
      WidgetTester tester,
    ) async {
      final daemon = api.Daemon(hostname: 'localhost:9998');
      Future<api.DaemonLookupResponse> mockLatest() async => api.DaemonLookupResponse(daemon: daemon);
      Future<api.Daemon> mockConnectable(api.Daemon d) async {
        throw const httpx.MissingTokenError();
      }

      await tester.pumpApp(
        ScopeMeta.fake(
          ds.loading.Pending(
            EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const Placeholder(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );

      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(find.byType(Placeholder), findsOneWidget);
    });

    testWidgets(
      'shows forbidden error when connectable returns 403',
      (WidgetTester tester) async {
        final daemon = api.Daemon(hostname: 'localhost:9998');
        Future<api.DaemonLookupResponse> mockLatest() async => api.DaemonLookupResponse(daemon: daemon);
        Future<api.Daemon> mockConnectable(api.Daemon d) async {
          throw http.Response('', 403);
        }

        await tester.pumpApp(
          ScopeMeta.fake(
            ds.loading.Pending(
              EndpointAuto(
                backoff: httpx.Backoff.constant(Duration.zero),
                const SizedBox(),
              ),
            ),
            daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
          ),
        );

        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
        expect(
          find.text(
            "you've attempted to access a service you havent been granted access to yet.",
          ),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'register flow: connectable 401 then tap Yes connects and shows child',
      (WidgetTester tester) async {
        final daemon = api.Daemon(hostname: 'localhost:9998');
        bool registerCalled = false;
        Future<api.DaemonLookupResponse> mockLatest() async => api.DaemonLookupResponse(daemon: daemon);
        Future<api.Daemon> mockConnectable(api.Daemon d) async {
          throw http.Response('', 401);
        }

        Future<api.Session> mockRegister(
          api.Identity identity, {
          String? host,
        }) async {
          registerCalled = true;
          return api.Session();
        }

        await tester.pumpApp(
          ScopeMeta.fake(
            ds.loading.Pending(
              EndpointAuto(
                register: mockRegister,
                backoff: httpx.Backoff.constant(Duration.zero),
                const Placeholder(),
              ),
            ),
            daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
          ),
        );

        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
        expect(find.text('Yes'), findsOneWidget);
        await tester.tap(find.text('Yes'));
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
        expect(registerCalled, true);
        expect(find.byType(Placeholder), findsOneWidget);
      },
    );

    testWidgets(
      'register flow: connectable 401 then tap Yes with register 409 shows conflict error',
      (WidgetTester tester) async {
        final daemon = api.Daemon(hostname: 'localhost:9998');
        Future<api.DaemonLookupResponse> mockLatest() async => api.DaemonLookupResponse(daemon: daemon);
        Future<api.Daemon> mockConnectable(api.Daemon d) async {
          throw http.Response('', 401);
        }

        Future<api.Session> mockRegister(
          api.Identity identity, {
          String? host,
        }) async {
          throw http.Response('', 409);
        }

        await tester.pumpApp(
          ScopeMeta.fake(
            ds.loading.Pending(
              EndpointAuto(
                register: mockRegister,
                backoff: httpx.Backoff.constant(Duration.zero),
                const Placeholder(),
              ),
            ),
            daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
          ),
        );

        await tester.pumpAndSettle();

        expect(find.text('Yes'), findsOneWidget);
        await tester.tap(find.text('Yes'));
        await tester.pumpAndSettle();

        expect(
          find.text("you've not yet been approved to access this library"),
          findsOneWidget,
        );
      },
    );

    testWidgets('defaults to the local daemon on ENOROUTE socket error', (
      WidgetTester tester,
    ) async {
      Future<api.DaemonLookupResponse> mockLatest() async {
        throw SocketException('', osError: OSError('', 113));
      }

      await tester.pumpApp(
        ScopeMeta.fake(
          ds.loading.Pending(
            EndpointAuto(
              backoff: httpx.Backoff.constant(Duration.zero),
              const Placeholder(),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest),
        ),
      );

      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(find.byType(Placeholder), findsOneWidget);
    });

    testWidgets('creates daemon when latest returns 404 and connects', (
      WidgetTester tester,
    ) async {
      final daemon = api.Daemon(hostname: 'localhost:9998');
      Future<api.DaemonLookupResponse> mockLatest() async {
        throw http.Response('', 404);
      }

      Future<api.DaemonCreateResponse> mockCreate(
        api.DaemonCreateRequest r,
      ) async {
        return api.DaemonCreateResponse(daemon: daemon);
      }

      Future<api.Daemon> mockConnectable(api.Daemon d) async => d;

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: ds.loading.Pending(
              EndpointAuto(
                backoff: httpx.Backoff.constant(Duration.zero),
                const Placeholder(),
              ),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, create: mockCreate, reachable: mockConnectable),
        ),
      );

      await tester.pumpAndSettle();

      expect(find.byType(Placeholder), findsOneWidget);
    });

    for (final entry in Resolutions.all.entries) {
      testWidgets(
        'defaults to the local daemon on offline socket error (loose) at ${entry.key}',
        (WidgetTester tester) async {
          Future<api.DaemonLookupResponse> mockLatest() async {
            throw SocketException('', osError: OSError('', 111));
          }

          await tester.pumpApp(
            physicalSize: entry.value,
            ScopeMeta.fake(
              ds.loading.Pending(
                EndpointAuto(
                  backoff: httpx.Backoff.constant(Duration.zero),
                  const Placeholder(),
                ),
              ),
              daemons: APIDaemons.fake(latest: mockLatest),
            ),
            fit: FlexFit.loose,
          );
          await tester.pumpAndSettle();
          expect(find.byType(Placeholder), findsOneWidget);
        },
      );

      testWidgets(
        'defaults to the local daemon on offline socket error (tight) at ${entry.key}',
        (WidgetTester tester) async {
          Future<api.DaemonLookupResponse> mockLatest() async {
            throw SocketException('', osError: OSError('', 111));
          }

          await tester.pumpApp(
            physicalSize: entry.value,
            ScopeMeta.fake(
              ds.loading.Pending(
                EndpointAuto(
                  backoff: httpx.Backoff.constant(Duration.zero),
                  const Placeholder(),
                ),
              ),
              daemons: APIDaemons.fake(latest: mockLatest),
            ),
            fit: FlexFit.tight,
          );
          await tester.pumpAndSettle();
          expect(find.byType(Placeholder), findsOneWidget);
        },
      );
    }

    for (final entry in Resolutions.all.entries) {
      testWidgets(
        'defaults to the local daemon on dns resolution failure (loose) at ${entry.key}',
        (WidgetTester tester) async {
          Future<api.DaemonLookupResponse> mockLatest() async {
            throw SocketException('', osError: OSError('', -2));
          }

          await tester.pumpApp(
            physicalSize: entry.value,
            ScopeMeta.fake(
              ds.loading.Pending(
                EndpointAuto(
                  backoff: httpx.Backoff.constant(Duration.zero),
                  const Placeholder(),
                ),
              ),
              daemons: APIDaemons.fake(latest: mockLatest),
            ),
            fit: FlexFit.loose,
          );
          await tester.pumpAndSettle();
          expect(find.byType(Placeholder), findsOneWidget);
        },
      );

      testWidgets(
        'defaults to the local daemon on dns resolution failure (tight) at ${entry.key}',
        (WidgetTester tester) async {
          Future<api.DaemonLookupResponse> mockLatest() async {
            throw SocketException('', osError: OSError('', -2));
          }

          await tester.pumpApp(
            physicalSize: entry.value,
            ScopeMeta.fake(
              ds.loading.Pending(
                EndpointAuto(
                  backoff: httpx.Backoff.constant(Duration.zero),
                  const Placeholder(),
                ),
              ),
              daemons: APIDaemons.fake(latest: mockLatest),
            ),
            fit: FlexFit.tight,
          );
          await tester.pumpAndSettle();
          expect(find.byType(Placeholder), findsOneWidget);
        },
      );

      testWidgets(
        'defaults to the local daemon on dns resolution failure (MaterialApp) at ${entry.key}',
        (WidgetTester tester) async {
          Future<api.DaemonLookupResponse> mockLatest() async {
            throw SocketException('', osError: OSError('', -2));
          }

          await tester.pumpApp(
            physicalSize: entry.value,
            ScopeMeta.fake(
              Scaffold(
                body: ds.loading.Pending(
                  EndpointAuto(
                    backoff: httpx.Backoff.constant(Duration.zero),
                    const Placeholder(),
                  ),
                ),
              ),
              daemons: APIDaemons.fake(latest: mockLatest),
            ),
          );
          await tester.pumpAndSettle();
          expect(find.byType(Placeholder), findsOneWidget);
        },
      );
    }

    testWidgets('shows loading indicator during daemon lookup', (
      WidgetTester tester,
    ) async {
      Future<api.DaemonLookupResponse> mockLatest() async {
        await Future.delayed(const Duration(seconds: 1));
        return api.DaemonLookupResponse(
          daemon: api.Daemon(hostname: 'localhost:9998'),
        );
      }

      Future<api.Daemon> mockConnectable(api.Daemon d) async => d;

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: ds.loading.Pending(
              EndpointAuto(
                backoff: httpx.Backoff.constant(Duration.zero),
                const SizedBox(),
              ),
            ),
          ),
          daemons: APIDaemons.fake(latest: mockLatest, reachable: mockConnectable),
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(find.byType(CircularProgressIndicator), findsOneWidget);

      await tester.pumpAndSettle();

      expect(find.byType(CircularProgressIndicator), findsNothing);
    });

    // regression: DaemonDropdown asserts its description is non-empty. before the daemon
    // resolves, EndpointAuto published a bare Daemon() (no hostname/description/id), which
    // renders as an empty label and fails that assert.
    testWidgets('changed is never blank while the daemon is still resolving', (WidgetTester tester) async {
      final pending = Completer<api.DaemonLookupResponse>();

      await tester.pumpApp(
        ScopeMeta.fake(
          MaterialApp(
            home: EndpointAuto(const SizedBox(key: ValueKey('child'))),
          ),
          // latest never completes, so refresh() never replaces the initial value.
          daemons: APIDaemons.fake(latest: () => pending.future),
        ),
      );
      await tester.pump();

      final context = tester.element(find.byKey(const ValueKey('child')));
      final current = EndpointAuto.of(context).changed.value;

      expect(
        DaemonTypography.description(current, isLocalDevice: (_) => false),
        isNotEmpty,
        reason: 'initial EndpointAuto.changed must have a description, hostname or id to display',
      );
    });
  });
}
