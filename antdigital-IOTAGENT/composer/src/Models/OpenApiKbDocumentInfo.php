<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class OpenApiKbDocumentInfo extends Model {
    protected $_name = [
        'docId' => 'doc_id',
        'fileName' => 'file_name',
        'fileType' => 'file_type',
        'fileSize' => 'file_size',
        'status' => 'status',
        'errorMessage' => 'error_message',
        'parseTaskId' => 'parse_task_id',
        'createdAt' => 'created_at',
    ];
    public function validate() {
        Model::validateRequired('docId', $this->docId, true);
        Model::validateRequired('fileName', $this->fileName, true);
        Model::validateRequired('status', $this->status, true);
        Model::validateRequired('createdAt', $this->createdAt, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->docId) {
            $res['doc_id'] = $this->docId;
        }
        if (null !== $this->fileName) {
            $res['file_name'] = $this->fileName;
        }
        if (null !== $this->fileType) {
            $res['file_type'] = $this->fileType;
        }
        if (null !== $this->fileSize) {
            $res['file_size'] = $this->fileSize;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->errorMessage) {
            $res['error_message'] = $this->errorMessage;
        }
        if (null !== $this->parseTaskId) {
            $res['parse_task_id'] = $this->parseTaskId;
        }
        if (null !== $this->createdAt) {
            $res['created_at'] = $this->createdAt;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return OpenApiKbDocumentInfo
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['doc_id'])){
            $model->docId = $map['doc_id'];
        }
        if(isset($map['file_name'])){
            $model->fileName = $map['file_name'];
        }
        if(isset($map['file_type'])){
            $model->fileType = $map['file_type'];
        }
        if(isset($map['file_size'])){
            $model->fileSize = $map['file_size'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['error_message'])){
            $model->errorMessage = $map['error_message'];
        }
        if(isset($map['parse_task_id'])){
            $model->parseTaskId = $map['parse_task_id'];
        }
        if(isset($map['created_at'])){
            $model->createdAt = $map['created_at'];
        }
        return $model;
    }
    // 文档ID（K07 状态查询/K08 删除的入参）
    /**
     * @example undefined
     * @var string
     */
    public $docId;

    // 文件名
    /**
     * @example undefined
     * @var string
     */
    public $fileName;

    // 文件类型（TXT/MD/JSON/CSV/XLSX/XLS/DOCX/DOC/PDF）
    /**
     * @example undefined
     * @var string
     */
    public $fileType;

    // 文件大小（字节）
    /**
     * @example undefined
     * @var string
     */
    public $fileSize;

    // 解析状态：PENDING/PROCESSING/COMPLETED/FAILED
    /**
     * @example undefined
     * @var string
     */
    public $status;

    // 解析失败原因（脱敏；仅 FAILED 时有值）
    /**
     * @example undefined
     * @var string
     */
    public $errorMessage;

    // 解析任务ID（可能尚未分配）
    /**
     * @example undefined
     * @var string
     */
    public $parseTaskId;

    // 创建时间（ISO 8601 带时区）
    /**
     * @example undefined
     * @var string
     */
    public $createdAt;

}
