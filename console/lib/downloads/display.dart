import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/lucene/queryer.controller.dart' show QueryController;
import 'downloading.list.dart';
import 'available.list.dart';

class Display extends StatefulWidget {
  final EdgeInsets padding;
  final List<Widget> leading;
  const Display({
    super.key,
    this.padding = EdgeInsets.zero,
    this.leading = const [],
  });

  @override
  State<Display> createState() => _DisplayState();
}

class _DisplayState extends State<Display> {
  final TextEditingController controller = QueryController();
  final StreamController<media.Download> refresh = StreamController<media.Download>.broadcast();

  @override
  void dispose() {
    controller.dispose();
    refresh.close();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ds.Container(
      padding: widget.padding,
      ds.loading.Guard(
        AvailableList(
          refresh,
          controller: controller,
          leading: widget.leading,
          trailing: [DownloadingListDisplay(refresh)],
        ),
      ),
    );
  }
}
