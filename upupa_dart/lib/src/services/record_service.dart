// upupa_dart/lib/src/services/record_service.dart
import 'base_service.dart';
import '../client.dart';
import '../models/record.dart';

class RecordService extends BaseService {
  RecordService(UpupaClient client) : super(client);

  Future<List<Record>> getList(
    String collectionName, {
    int page = 1,
    int perPage = 30,
    String? filter,
    String? sort,
    String? expand,
  }) async {
    final queryParams = <String, String>{
      'page': page.toString(),
      'perPage': perPage.toString(),
      if (filter != null && filter.isNotEmpty) 'filter': filter,
      if (sort != null && sort.isNotEmpty) 'sort': sort,
      if (expand != null && expand.isNotEmpty) 'expand': expand,
    };

    final uri = Uri.parse(
      '/api/v1/collections/$collectionName/records',
    ).replace(queryParameters: queryParams);

    final response = await client.sendGet(uri.toString());
    final data = handleResponse(response);

    if (data is List) {
      return data
          .map((jsonItem) => Record.fromJson(jsonItem as Map<String, dynamic>))
          .toList();
    }
    return [];
  }

  Future<Record> getOne(
    String collectionName,
    String recordId, {
    String? expand,
  }) async {
    var path = '/api/v1/collections/$collectionName/records/$recordId';
    if (expand != null && expand.isNotEmpty) {
      path = Uri.parse(
        path,
      ).replace(queryParameters: {'expand': expand}).toString();
    }

    final response = await client.sendGet(path);
    final data = handleResponse(response) as Map<String, dynamic>;
    return Record.fromJson(data);
  }

  Future<Record> create(
    String collectionName,
    Map<String, dynamic> bodyData,
  ) async {
    final response = await client.sendPost(
      '/api/v1/collections/$collectionName/records',
      body: bodyData,
    );
    final data = handleResponse(response) as Map<String, dynamic>;
    return Record.fromJson(data);
  }

  Future<Record> update(
    String collectionName,
    String recordId,
    Map<String, dynamic> bodyData,
  ) async {
    final response = await client.sendPatch(
      '/api/v1/collections/$collectionName/records/$recordId',
      body: bodyData,
    );
    final data = handleResponse(response) as Map<String, dynamic>;
    return Record.fromJson(data);
  }

  Future<void> delete(String collectionName, String recordId) async {
    final response = await client.sendDelete(
      '/api/v1/collections/$collectionName/records/$recordId',
    );
    handleResponse(response);
  }

  Future<dynamic> batch(
    String collectionName,
    List<Map<String, dynamic>> operations,
  ) async {
    final response = await client.sendPost(
      '/api/v1/collections/$collectionName/records/batch',
      body: {'operations': operations},
    );
    return handleResponse(response);
  }
}
