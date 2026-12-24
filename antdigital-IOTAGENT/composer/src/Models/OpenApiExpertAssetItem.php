<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class OpenApiExpertAssetItem extends Model {
    protected $_name = [
        'pluginId' => 'plugin_id',
        'name' => 'name',
        'type' => 'type',
        'revision' => 'revision',
    ];
    public function validate() {
        Model::validateRequired('pluginId', $this->pluginId, true);
        Model::validateRequired('name', $this->name, true);
        Model::validateRequired('type', $this->type, true);
        Model::validateRequired('revision', $this->revision, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->pluginId) {
            $res['plugin_id'] = $this->pluginId;
        }
        if (null !== $this->name) {
            $res['name'] = $this->name;
        }
        if (null !== $this->type) {
            $res['type'] = $this->type;
        }
        if (null !== $this->revision) {
            $res['revision'] = $this->revision;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return OpenApiExpertAssetItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['plugin_id'])){
            $model->pluginId = $map['plugin_id'];
        }
        if(isset($map['name'])){
            $model->name = $map['name'];
        }
        if(isset($map['type'])){
            $model->type = $map['type'];
        }
        if(isset($map['revision'])){
            $model->revision = $map['revision'];
        }
        return $model;
    }
    // 资产插件ID
    /**
     * @example computer-endpoint-mcp
     * @var string
     */
    public $pluginId;

    // 资产名称
    /**
     * @example 电脑操作端点
     * @var string
     */
    public $name;

    // 资产类型：SKILL/MCP
    /**
     * @example MCP
     * @var string
     */
    public $type;

    // 资产修订号
    /**
     * @example 3
     * @var string
     */
    public $revision;

}
