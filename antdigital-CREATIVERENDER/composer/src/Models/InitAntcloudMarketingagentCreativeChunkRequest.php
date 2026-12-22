<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class InitAntcloudMarketingagentCreativeChunkRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'fileName' => 'file_name',
        'totalBytes' => 'total_bytes',
        'requestId' => 'request_id',
    ];
    public function validate() {
        Model::validateRequired('fileName', $this->fileName, true);
        Model::validateRequired('totalBytes', $this->totalBytes, true);
        Model::validateRequired('requestId', $this->requestId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->fileName) {
            $res['file_name'] = $this->fileName;
        }
        if (null !== $this->totalBytes) {
            $res['total_bytes'] = $this->totalBytes;
        }
        if (null !== $this->requestId) {
            $res['request_id'] = $this->requestId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return InitAntcloudMarketingagentCreativeChunkRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['file_name'])){
            $model->fileName = $map['file_name'];
        }
        if(isset($map['total_bytes'])){
            $model->totalBytes = $map['total_bytes'];
        }
        if(isset($map['request_id'])){
            $model->requestId = $map['request_id'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 文件名
    /**
     * @var string
     */
    public $fileName;

    // 文件总字节数
    /**
     * @var int
     */
    public $totalBytes;

    // 调用方幂等请求ID
    /**
     * @var string
     */
    public $requestId;

}
