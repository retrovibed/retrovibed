import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/profiles.dart' as profiles;
import 'package:retrovibed/lucene/queryer.controller.dart' show QueryController;

class Display extends StatefulWidget {
  final AlignmentGeometry alignment;
  final EdgeInsets? margin;
  final EdgeInsets? padding;
  const Display({
    super.key,
    this.alignment = Alignment.topLeft,
    this.margin,
    this.padding,
  });

  @override
  State<Display> createState() => _DisplayState();
}

class _DisplayState extends State<Display> {
  final TextEditingController controller = QueryController();
  final ValueNotifier<int> events = ValueNotifier(0);

  @override
  void dispose() {
    controller.dispose();
    events.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ds.Container(
      padding: widget.padding ?? defaults.padding,
      margin: widget.margin ?? defaults.margin,
      profiles.ListDisplay(controller: controller, events: events),
    );
  }
}
