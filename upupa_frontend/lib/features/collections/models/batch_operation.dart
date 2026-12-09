// upupa_frontend/lib/features/collections/models/batch_operation.dart
import 'record.dart';

enum BatchAction { create, update, delete }

extension BatchActionExtension on BatchAction {
  String get value {
    switch (this) {
      case BatchAction.create:
        return 'create';
      case BatchAction.update:
        return 'update';
      case BatchAction.delete:
        return 'delete';
    }
  }

  static BatchAction fromString(String raw) {
    switch (raw.toLowerCase().trim()) {
      case 'create':
        return BatchAction.create;
      case 'update':
        return BatchAction.update;
      case 'delete':
        return BatchAction.delete;
      default:
        throw ArgumentError('Unsupported batch action: $raw');
    }
  }
}

class BatchOperation {
  final BatchAction action;
  final String? id;
  final Map<String, dynamic>? data;

  BatchOperation({required this.action, this.id, this.data});

  factory BatchOperation.create(Map<String, dynamic> data) =>
      BatchOperation(action: BatchAction.create, data: data);

  factory BatchOperation.update(String id, Map<String, dynamic> data) =>
      BatchOperation(action: BatchAction.update, id: id, data: data);

  factory BatchOperation.delete(String id) =>
      BatchOperation(action: BatchAction.delete, id: id);

  Map<String, dynamic> toJson() {
    final map = <String, dynamic>{'action': action.value};
    if (id != null && id!.isNotEmpty) {
      map['id'] = id;
    }
    if (data != null) {
      map['data'] = data;
    }
    return map;
  }
}

class BatchItemResult {
  final int index;
  final String action;
  final String? id;
  final bool success;
  final String? error;
  final Record? record;

  BatchItemResult({
    required this.index,
    required this.action,
    this.id,
    required this.success,
    this.error,
    this.record,
  });

  factory BatchItemResult.fromJson(Map<String, dynamic> json) {
    return BatchItemResult(
      index: json['index'] ?? 0,
      action: json['action'] ?? '',
      id: json['id'],
      success: json['success'] ?? false,
      error: json['error'],
      record: json['record'] != null ? Record.fromJson(json['record']) : null,
    );
  }
}

class BatchResponse {
  final bool atomic;
  final int total;
  final int succeeded;
  final int failed;
  final List<BatchItemResult> results;

  BatchResponse({
    required this.atomic,
    required this.total,
    required this.succeeded,
    required this.failed,
    required this.results,
  });

  factory BatchResponse.fromJson(Map<String, dynamic> json) {
    final rawResults = (json['results'] as List<dynamic>? ?? []);
    return BatchResponse(
      atomic: json['atomic'] ?? false,
      total: json['total'] ?? rawResults.length,
      succeeded: json['succeeded'] ?? 0,
      failed: json['failed'] ?? 0,
      results: rawResults.map((e) => BatchItemResult.fromJson(e)).toList(),
    );
  }
}
