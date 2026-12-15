import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'api.dart' as api;
import 'device.typography.dart';
import 'ffi.retro.api.dart';

class DaemonEdit extends StatelessWidget {
  final api.Daemon current;
  final forms.FnOnChange<api.Daemon> onChange;
  final Widget deletable;
  final EdgeInsets padding;
  const DaemonEdit({
    super.key,
    required this.current,
    this.onChange = forms.FnOnChangeNoop,
    this.deletable = ds.Empty,
    this.padding = EdgeInsets.zero,
  });

  @override
  Widget build(BuildContext context) {
    final local = context.ffiretro.isLocalDevice(current);
    return forms.Container(
      padding: padding,
      Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          forms.Field(
            label: Text("description"),
            // the local device's description is derived, not stored.
            input: TextFormField(
              readOnly: local,
              enabled: !local,
              initialValue: DaemonTypography.description(current, isLocalDevice: context.ffiretro.isLocalDevice),
              onChanged: (v) => onChange(current..description = v),
            ),
            trailing: [deletable],
          ),
          forms.Field(
            label: Text("hostname"),
            input: TextFormField(
              decoration: InputDecoration(helperText: "hostname and port for the retrovibed instance"),
              initialValue: current.hostname,
              onChanged: (v) => onChange(current..hostname = v),
            ),
          ),
        ],
      ),
    );
  }
}
