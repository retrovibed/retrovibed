import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:path/path.dart' as p;

Future<void> main() async {
  final root = _findProjectRoot(Directory.current.path);
  final libDir = Directory(p.join(root, 'lib'));
  final previewDir = Directory(p.join(root, 'preview'));
  final entries = <_PreviewEntry>[];

  await for (final entity in libDir.list(recursive: true)) {
    if (entity is! File || !entity.path.endsWith('.dart')) continue;
    if (entity.path.endsWith('.gen.dart')) continue;

    final result = parseFile(
      path: entity.path,
      featureSet: FeatureSet.latestLanguageVersion(),
    );
    final visitor = _PreviewVisitor(entity.path, libDir.path);
    result.unit.accept(visitor);
    entries.addAll(visitor.entries);
  }

  final buf = StringBuffer()
    ..writeln("import 'package:flutter/widgets.dart';")
    ..writeln();

  final imports = entries.map((e) => e.importUri).toSet().toList()..sort();
  for (final uri in imports) {
    buf.writeln("import '$uri';");
  }

  buf
    ..writeln()
    ..writeln('final List<Widget Function()> discovered = [');
  for (final entry in entries) {
    buf.writeln('  ${entry.invocation},');
  }
  buf.writeln('];');

  await previewDir.create(recursive: true);
  final outPath = p.join(previewDir.path, 'preview.registry.gen.dart');
  await File(outPath).writeAsString(buf.toString());
}

String _findProjectRoot(String startDir) {
  var dir = Directory(p.normalize(startDir));
  while (true) {
    if (File(p.join(dir.path, 'pubspec.yaml')).existsSync()) {
      return dir.path;
    }
    final parent = dir.parent;
    if (parent.path == dir.path) {
      return Directory.current.path;
    }
    dir = parent;
  }
}

class _PreviewEntry {
  final String importUri;
  final String invocation;
  _PreviewEntry(this.importUri, this.invocation);
}

class _PreviewVisitor extends RecursiveAstVisitor<void> {
  final String filePath;
  final String libPath;
  final List<_PreviewEntry> entries = [];

  _PreviewVisitor(this.filePath, this.libPath);

  String get _relImport {
    final rel = p.relative(filePath, from: p.dirname(libPath));
    return p.posix.joinAll(p.split(rel));
  }

  bool _hasPreviewAnnotation(NodeList<Annotation> metadata) {
    return metadata.any((a) {
      final name = a.name.name;
      return name == 'Preview' || name.endsWith('Preview');
    });
  }

  @override
  void visitFunctionDeclaration(FunctionDeclaration node) {
    if (_hasPreviewAnnotation(node.metadata)) {
      entries.add(_PreviewEntry(_relImport, '() => ${node.name.lexeme}()'));
    }
    super.visitFunctionDeclaration(node);
  }

  @override
  void visitMethodDeclaration(MethodDeclaration node) {
    if (node.isStatic && _hasPreviewAnnotation(node.metadata)) {
      final parent = node.parent;
      if (parent is ClassDeclaration) {
        final className = parent.namePart.typeName.lexeme;
        entries.add(_PreviewEntry(_relImport, '() => $className.${node.name.lexeme}()'));
      }
    }
    super.visitMethodDeclaration(node);
  }

  @override
  void visitClassDeclaration(ClassDeclaration node) {
    final className = node.namePart.typeName.lexeme;
    if (node.body case BlockClassBody body) {
      for (final member in body.members) {
        if (member is ConstructorDeclaration && _hasPreviewAnnotation(member.metadata)) {
          final ctor = member.name == null ? className : '$className.${member.name!.lexeme}';
          entries.add(_PreviewEntry(_relImport, '() => $ctor()'));
        }
      }
    }
    super.visitClassDeclaration(node);
  }
}
