<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class OpenApiExpertImportAssetItem extends Model {
    protected $_name = [
        'localId' => 'local_id',
        'pluginId' => 'plugin_id',
        'type' => 'type',
        'reused' => 'reused',
    ];
    public function validate() {
        Model::validateRequired('localId', $this->localId, true);
        Model::validateRequired('pluginId', $this->pluginId, true);
        Model::validateRequired('type', $this->type, true);
        Model::validateRequired('reused', $this->reused, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->localId) {
            $res['local_id'] = $this->localId;
        }
        if (null !== $this->pluginId) {
            $res['plugin_id'] = $this->pluginId;
        }
        if (null !== $this->type) {
            $res['type'] = $this->type;
        }
        if (null !== $this->reused) {
            $res['reused'] = $this->reused;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return OpenApiExpertImportAssetItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['local_id'])){
            $model->localId = $map['local_id'];
        }
        if(isset($map['plugin_id'])){
            $model->pluginId = $map['plugin_id'];
        }
        if(isset($map['type'])){
            $model->type = $map['type'];
        }
        if(isset($map['reused'])){
            $model->reused = $map['reused'];
        }
        return $model;
    }
    // 专家包内依赖声明的 localId
    /**
     * @example computer
     * @var string
     */
    public $localId;

    // 新建或复用的资产插件ID
    /**
     * @example computer-endpoint-mcp
     * @var string
     */
    public $pluginId;

    // 资产类型：SKILL/MCP
    /**
     * @example MCP
     * @var string
     */
    public $type;

    // 是否复用已有资产（false 为本次新建）
    /**
     * @example false
     * @var bool
     */
    public $reused;

}
