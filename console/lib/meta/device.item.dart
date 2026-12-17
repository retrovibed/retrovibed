import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dart' as api;
import 'device.typography.dart';

typedef DaemonOnSelect = Future<api.Daemon> Function(BuildContext context, api.Daemon daemon);

class DaemonDropdownItem extends StatefulWidget {
  final api.Daemon library;
  final void Function(api.Daemon) onTap;
  final DaemonOnSelect onSelect;

  const DaemonDropdownItem({
    super.key,
    required this.library,
    required this.onTap,
    required this.onSelect,
  });

  @override
  State<DaemonDropdownItem> createState() => _DaemonDropdownItemState();
}

class _DaemonDropdownItemState extends State<DaemonDropdownItem> with ds.LoadingState {
  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ds.ErrorScreen(
      cause: cause,
      tint: defaults.dangerTint,
      ds.TableRow.single(
        DaemonTypography(
          widget.library,
        ),
        onTap: () {
          return widget
              .onSelect(context, widget.library)
              .then((v) => widget.onTap(v))
              .catchError((cause) {
                setState(() {
                  this.cause = ds.Errors.httpauto(cause, onTap: reseterr);
                });
              }, test: httpx.ErrorsTest.httpauto)
              .catchError((cause) {
                setState(() {
                  this.cause = ds.Error.offline(
                    cause,
                    onTap: reseterr,
                  );
                });
              }, test: ds.ErrorTests.offline)
              .catchError((e) {
                setState(() {
                  cause = ds.Error.unknown(e, onTap: reseterr);
                });
              });
        },
      ),
    );
  }
}
